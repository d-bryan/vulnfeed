package msrc

import (
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// repo is the upstream repository that publishes the files (design D2).
const repo = "vulsio/windows-vuln-feed"

// The two published files, relative to the repository root
// (pkg/cmd/root.go:64,79 at the pinned commit).
const (
	vulnerabilityFile = "dist/vulnerability/vulnerability.json.gz"
	supersedenceFile  = "dist/supercedence/supercedence.json.gz"
)

// Limits per file (design D2). They are design choices, not settings: today
// the vulnerability file is 10.5 MB gzipped and 244 MB as JSON.
const (
	maxCompressed   = 64 << 20 // 64 MiB
	maxDecompressed = 1 << 30  // 1 GiB
)

// requestTimeout bounds each request, on top of the run's context.
const requestTimeout = 5 * time.Minute

// errTooLarge means a file passed one of its size limits.
var errTooLarge = errors.New("file passes its size limit")

// commitSHA is the commits API's answer for application/vnd.github.sha.
var commitSHA = regexp.MustCompile(`^[0-9a-f]{40}$`)

// fetcher resolves the ref and downloads the files over its own client
// (design D2).
type fetcher struct {
	client           *http.Client
	apiBase, rawBase string
}

// newFetcher builds the client: default TLS roots, ingest.http_proxy when it
// is set and the environment's proxy settings otherwise, as the upstream
// fetchers do with an empty setting.
func (s *Source) newFetcher() (*fetcher, error) {
	proxy := http.ProxyFromEnvironment
	if s.httpProxy != "" {
		u, err := url.Parse(s.httpProxy)
		if err != nil {
			// config validates it first; never repeat it, it may hold credentials.
			return nil, errors.New("ingest.http_proxy is not a valid URL")
		}
		proxy = http.ProxyURL(u)
	}
	tr, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return nil, errors.New("http.DefaultTransport is not an *http.Transport")
	}
	tr = tr.Clone()
	tr.Proxy = proxy
	return &fetcher{
		client:  &http.Client{Transport: tr, Timeout: requestTimeout, CheckRedirect: checkRedirect},
		apiBase: strings.TrimSuffix(s.apiBase, "/"),
		rawBase: strings.TrimSuffix(s.rawBase, "/"),
	}, nil
}

// maxRedirects is how many redirects one request may follow, as Go's
// default policy allows.
const maxRedirects = 10

// checkRedirect follows a redirect only to the scheme and host of the
// chain's first request, at most maxRedirects times (spec msrc-source,
// "MSRC redirects stay on GitHub over HTTPS"; harden-ingest-fetch design
// D7). In production the first request is https on api.github.com or
// raw.githubusercontent.com, so a redirect can neither downgrade nor leave
// the host. A refused target is never requested; the error names only its
// scheme and host.
func checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return fmt.Errorf("redirect refused: stopped after %d redirects", maxRedirects)
	}
	first := via[0].URL
	if req.URL.Scheme != first.Scheme || !strings.EqualFold(req.URL.Host, first.Host) {
		return fmt.Errorf("redirect to %s://%s refused: only %s://%s is followed", req.URL.Scheme, req.URL.Host, first.Scheme, first.Host)
	}
	return nil
}

// get sends a GET for rawURL and returns the response if it is 200.
func (f *fetcher) get(ctx context.Context, rawURL, accept string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	req.Header.Set("User-Agent", "vulnfeed")
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("%s answered %s", req.URL.Redacted(), resp.Status)
	}
	return resp, nil
}

// resolve turns ref into the commit SHA it names, with one call to the
// commits API (design D2; spec msrc-source, "MSRC data comes from one commit
// of the configured ref").
func (f *fetcher) resolve(ctx context.Context, ref string) (string, error) {
	u := f.apiBase + "/repos/" + repo + "/commits/" + url.PathEscape(ref)
	resp, err := f.get(ctx, u, "application/vnd.github.sha")
	if err != nil {
		return "", fmt.Errorf("resolve ref %q: %w", ref, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 256))
	if err != nil {
		return "", fmt.Errorf("resolve ref %q: %w", ref, err)
	}
	sha := strings.TrimSpace(string(body))
	if !commitSHA.MatchString(sha) {
		return "", fmt.Errorf("resolve ref %q: the answer is not a 40-character lower-case commit SHA", ref)
	}
	return sha, nil
}

// download saves the file at path in commit sha into dir and returns where
// it saved it. A body over maxCompressed fails with errTooLarge.
func (f *fetcher) download(ctx context.Context, sha, path, dir string) (string, error) {
	u := f.rawBase + "/" + repo + "/" + sha + "/" + path
	resp, err := f.get(ctx, u, "")
	if err != nil {
		return "", fmt.Errorf("download %s: %w", path, err)
	}
	defer func() { _ = resp.Body.Close() }()

	out, err := os.CreateTemp(dir, filepath.Base(path)+".*")
	if err != nil {
		return "", fmt.Errorf("download %s: %w", path, err)
	}
	n, copyErr := io.Copy(out, io.LimitReader(resp.Body, maxCompressed+1))
	closeErr := out.Close()
	switch {
	case copyErr != nil:
		return "", fmt.Errorf("download %s: %w", path, copyErr)
	case closeErr != nil:
		return "", fmt.Errorf("download %s: %w", path, closeErr)
	case n > maxCompressed:
		return "", fmt.Errorf("download %s: over %d MiB compressed: %w", path, maxCompressed>>20, errTooLarge)
	}
	return out.Name(), nil
}

// downloadBoth saves both files of commit sha into a new directory under
// os.TempDir, before any write to the store begins, so a failed download
// leaves nothing half-written (design D2). cleanup removes the directory; it
// is set only when err is nil.
func (f *fetcher) downloadBoth(ctx context.Context, sha string) (vulnPath, supPath string, cleanup func(), err error) {
	dir, err := os.MkdirTemp("", "vulnfeed-msrc-*")
	if err != nil {
		return "", "", nil, fmt.Errorf("create a temporary directory: %w", err)
	}
	remove := func() { _ = os.RemoveAll(dir) } // a leftover temp dir is harmless
	if vulnPath, err = f.download(ctx, sha, vulnerabilityFile, dir); err != nil {
		remove()
		return "", "", nil, err
	}
	if supPath, err = f.download(ctx, sha, supersedenceFile, dir); err != nil {
		remove()
		return "", "", nil, err
	}
	return vulnPath, supPath, remove, nil
}

// openGzip opens a downloaded file for reading as decompressed JSON. Reading
// past limit bytes (maxDecompressed, outside tests) fails with errTooLarge
// instead of truncating.
func openGzip(path string, limit int64) (io.ReadCloser, error) {
	file, err := os.Open(path) //nolint:gosec // a temporary file this module created
	if err != nil {
		return nil, err
	}
	zr, err := gzip.NewReader(file)
	if err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("not a gzip file: %w", err)
	}
	return &cappedReader{r: zr, limit: limit, left: limit, closers: []io.Closer{zr, file}}, nil
}

// cappedReader returns errTooLarge once more than limit bytes are read;
// left is what remains of limit.
type cappedReader struct {
	r           io.Reader
	limit, left int64
	closers     []io.Closer
}

func (c *cappedReader) Read(p []byte) (int, error) {
	if int64(len(p)) > c.left+1 {
		p = p[:c.left+1]
	}
	n, err := c.r.Read(p)
	c.left -= int64(n)
	if c.left < 0 {
		return n, fmt.Errorf("over %d MiB decompressed: %w", c.limit>>20, errTooLarge)
	}
	return n, err
}

func (c *cappedReader) Close() error {
	var errs []error
	for _, cl := range c.closers {
		errs = append(errs, cl.Close())
	}
	return errors.Join(errs...)
}
