package msrc

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	shaA = "eaf98924d2a791efbf172a16fdf88bf20919e413"
	shaB = "7ae8c4106cc0a1b2c3d4e5f60718293a4b5c6d7e"
)

// newTestFetcher returns a fetcher whose API and raw bases are srv.
func newTestFetcher(t *testing.T, srv *httptest.Server, proxy string) *fetcher {
	t.Helper()
	s := NewSource(defaultMSRC, proxy, WithBaseURLs(srv.URL, srv.URL))
	f, err := s.newFetcher()
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// Spec msrc-source, "MSRC data comes from one commit of the configured
// ref" (design D2): the commits API answers a bare SHA.
func TestResolveRef(t *testing.T) {
	var gotPath, gotAccept string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotAccept = r.URL.EscapedPath(), r.Header.Get("Accept")
		switch r.URL.EscapedPath() {
		case "/repos/vulsio/windows-vuln-feed/commits/main":
			_, _ = io.WriteString(w, shaA)
		case "/repos/vulsio/windows-vuln-feed/commits/release%2Fv1":
			_, _ = io.WriteString(w, shaB+"\n")
		case "/repos/vulsio/windows-vuln-feed/commits/short":
			_, _ = io.WriteString(w, "abc123")
		case "/repos/vulsio/windows-vuln-feed/commits/upper":
			_, _ = io.WriteString(w, strings.ToUpper(shaA))
		default:
			http.Error(w, `{"message":"No commit found for SHA: nope"}`, http.StatusUnprocessableEntity)
		}
	}))
	defer srv.Close()
	f := newTestFetcher(t, srv, "")
	ctx := context.Background()

	if sha, err := f.resolve(ctx, "main"); err != nil || sha != shaA {
		t.Errorf("resolve(main) = %q, %v; want %s", sha, err, shaA)
	}
	if gotAccept != "application/vnd.github.sha" {
		t.Errorf("Accept = %q, want application/vnd.github.sha", gotAccept)
	}
	if sha, err := f.resolve(ctx, "release/v1"); err != nil || sha != shaB {
		t.Errorf("resolve(release/v1) = %q, %v (path %s); want %s", sha, err, gotPath, shaB)
	}
	_, err := f.resolve(ctx, "nope")
	if err == nil || !strings.Contains(err.Error(), `"nope"`) || !strings.Contains(err.Error(), "422") {
		t.Errorf("resolve(nope) error = %v, want one naming the ref and 422", err)
	}
	for _, ref := range []string{"short", "upper"} {
		if sha, err := f.resolve(ctx, ref); err == nil {
			t.Errorf("resolve(%s) = %q, want an error for a body that is not 40 lower-case hex characters", ref, sha)
		}
	}
}

// writeChunks writes n bytes of b's pattern to w.
func writeChunks(w io.Writer, n int64) error {
	chunk := bytes.Repeat([]byte{0x1f}, 1<<20)
	for n > 0 {
		c := chunk
		if int64(len(c)) > n {
			c = c[:n]
		}
		if _, err := w.Write(c); err != nil {
			return err
		}
		n -= int64(len(c))
	}
	return nil
}

// Design D2: each file is capped compressed (64 MiB) and decompressed
// (1 GiB); passing a cap is an error, never a truncated success.
func TestDownloadLimits(t *testing.T) {
	// zeros is a gzip stream that decompresses to one byte past the cap.
	var zeros bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&zeros, gzip.BestSpeed)
	if _, err := io.CopyN(zw, zeroReader{}, maxDecompressed+1); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/big.gz"):
			_ = writeChunks(w, maxCompressed+1)
		case strings.HasSuffix(r.URL.Path, "/exact.gz"):
			_ = writeChunks(w, maxCompressed)
		case strings.HasSuffix(r.URL.Path, "/bomb.gz"):
			_, _ = w.Write(zeros.Bytes())
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	f := newTestFetcher(t, srv, "")
	ctx := context.Background()
	dir := t.TempDir()

	if _, err := f.download(ctx, shaA, "dist/big.gz", dir); !errors.Is(err, errTooLarge) {
		t.Errorf("compressed body over 64 MiB: err = %v, want errTooLarge", err)
	}
	if p, err := f.download(ctx, shaA, "dist/exact.gz", dir); err != nil {
		t.Errorf("compressed body of exactly 64 MiB: %v", err)
	} else if fi, _ := os.Stat(p); fi.Size() != maxCompressed {
		t.Errorf("saved %d bytes, want %d", fi.Size(), maxCompressed)
	}
	if _, err := f.download(ctx, shaA, "dist/missing.gz", dir); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("missing file: err = %v, want one naming 404", err)
	}

	p, err := f.download(ctx, shaA, "dist/bomb.gz", dir)
	if err != nil {
		t.Fatal(err)
	}
	r, err := openGzip(p, maxDecompressed)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	if _, err := io.Copy(io.Discard, r); !errors.Is(err, errTooLarge) {
		t.Errorf("decompressing past 1 GiB: err = %v, want errTooLarge", err)
	}
	if _, err := filepath.Rel(dir, p); err != nil || filepath.Dir(p) != dir {
		t.Errorf("file saved at %s, want it in %s", p, dir)
	}
}

// Design D2: downloads ask for the file at the resolved commit.
func TestDownloadPath(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Path
		_, _ = io.WriteString(w, "x")
	}))
	defer srv.Close()
	if _, err := newTestFetcher(t, srv, "").download(context.Background(), shaA, vulnerabilityFile, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if want := "/vulsio/windows-vuln-feed/" + shaA + "/dist/vulnerability/vulnerability.json.gz"; got != want {
		t.Errorf("path = %s, want %s", got, want)
	}
}

// Design D2: a configured ingest.http_proxy carries the requests.
func TestDownloadProxy(t *testing.T) {
	var proxied string
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxied = r.URL.String() // a proxy receives the absolute URL
		_, _ = io.WriteString(w, shaA)
	}))
	defer proxy.Close()
	s := NewSource(defaultMSRC, proxy.URL, WithBaseURLs("http://upstream.invalid", "http://upstream.invalid"))
	f, err := s.newFetcher()
	if err != nil {
		t.Fatal(err)
	}
	if sha, err := f.resolve(context.Background(), "main"); err != nil || sha != shaA {
		t.Fatalf("resolve through the proxy = %q, %v", sha, err)
	}
	if !strings.HasPrefix(proxied, "http://upstream.invalid/repos/vulsio/windows-vuln-feed/commits/main") {
		t.Errorf("proxy saw %q, want the upstream URL", proxied)
	}
}

// zeroReader reads zeros forever.
type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

// Design D1 (fix-integration-test-budget): openGzip stops at the limit it
// is given, not only at maxDecompressed: exactly the limit reads, one byte
// more fails with errTooLarge.
func TestOpenGzipLimit(t *testing.T) {
	const limit = 1 << 20
	for _, tc := range []struct {
		size    int64
		tooLong bool
	}{{limit, false}, {limit + 1, true}} {
		var b bytes.Buffer
		zw := gzip.NewWriter(&b)
		if _, err := io.CopyN(zw, zeroReader{}, tc.size); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(t.TempDir(), "f.gz")
		if err := os.WriteFile(p, b.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		r, err := openGzip(p, limit)
		if err != nil {
			t.Fatal(err)
		}
		n, err := io.Copy(io.Discard, r)
		_ = r.Close()
		if tc.tooLong != errors.Is(err, errTooLarge) {
			t.Errorf("%d bytes with a %d-byte limit: read %d, err = %v", tc.size, limit, n, err)
		}
	}
}
