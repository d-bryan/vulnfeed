// Package msrctest provides a fake windows-vuln-feed for tests of the msrc
// module and its wiring: it answers the GitHub commits API and serves the
// published files by commit, as GitHub does (add-msrc-module design D2).
// Only tests import it. Its fixtures are hand-built, never real MSRC data
// (design D11).
package msrctest

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// The published files, relative to the repository root.
const (
	VulnerabilityFile = "dist/vulnerability/vulnerability.json.gz"
	SupersedenceFile  = "dist/supercedence/supercedence.json.gz"
)

const (
	commitsPrefix = "/repos/vulsio/windows-vuln-feed/commits/"
	rawPrefix     = "/vulsio/windows-vuln-feed/"
)

// Upstream is a running fake. Use URL as both base URLs of the source.
type Upstream struct {
	*httptest.Server

	mu    sync.Mutex
	refs  map[string]string // ref -> commit SHA
	files map[string][]byte // sha + "/" + path -> body
	gets  int               // file requests served or refused
}

// Start starts a fake upstream that the caller closes. cmd/synthdata uses
// it; a test uses New.
func Start() *Upstream {
	u := &Upstream{refs: map[string]string{}, files: map[string][]byte{}}
	u.Server = httptest.NewServer(http.HandlerFunc(u.serve))
	return u
}

// New starts a fake upstream that is closed when the test ends.
func New(t *testing.T) *Upstream {
	t.Helper()
	u := Start()
	t.Cleanup(u.Close)
	return u
}

// Publish stores both files of commit sha, gzipped, and points ref at it.
func (u *Upstream) Publish(t *testing.T, ref, sha, vulnerabilities, supersedence string) {
	t.Helper()
	u.SetFile(sha, VulnerabilityFile, Gzip(t, vulnerabilities))
	u.SetFile(sha, SupersedenceFile, Gzip(t, supersedence))
	u.Point(ref, sha)
}

// DatasetSHA is the commit PublishDataset publishes: fixed, so a dataset
// does not depend on when it was made.
const DatasetSHA = "5eed0000000000000000000000000000d0000001"

// PublishDataset publishes the invented dataset of cmd/synthdata as commit
// DatasetSHA and points ref at it. The two documents are hand-written, like
// every fixture of this package (design D11).
func (u *Upstream) PublishDataset(ref string) error {
	for path, doc := range map[string]string{
		VulnerabilityFile: datasetVulnerabilities,
		SupersedenceFile:  datasetSupersedence,
	} {
		body, err := gzipString(doc)
		if err != nil {
			return fmt.Errorf("compress %s: %w", path, err)
		}
		u.SetFile(DatasetSHA, path, body)
	}
	u.Point(ref, DatasetSHA)
	return nil
}

// Point makes ref resolve to sha.
func (u *Upstream) Point(ref, sha string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.refs[ref] = sha
}

// SetFile stores body as the file at path in commit sha; nil removes it.
func (u *Upstream) SetFile(sha, path string, body []byte) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if body == nil {
		delete(u.files, sha+"/"+path)
		return
	}
	u.files[sha+"/"+path] = body
}

// FileRequests is how many file downloads were asked for.
func (u *Upstream) FileRequests() int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.gets
}

func (u *Upstream) serve(w http.ResponseWriter, r *http.Request) {
	u.mu.Lock()
	defer u.mu.Unlock()
	switch p := r.URL.Path; {
	case strings.HasPrefix(p, commitsPrefix):
		sha, ok := u.refs[strings.TrimPrefix(p, commitsPrefix)]
		if !ok {
			http.Error(w, `{"message":"No commit found for SHA"}`, http.StatusUnprocessableEntity)
			return
		}
		_, _ = io.WriteString(w, sha)
	case strings.HasPrefix(p, rawPrefix):
		u.gets++
		body, ok := u.files[strings.TrimPrefix(p, rawPrefix)]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(body)
	default:
		http.NotFound(w, r)
	}
}

// Gzip compresses s.
func Gzip(t *testing.T, s string) []byte {
	t.Helper()
	b, err := gzipString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func gzipString(s string) ([]byte, error) {
	var b bytes.Buffer
	zw := gzip.NewWriter(&b)
	if _, err := io.WriteString(zw, s); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
