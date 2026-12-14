package oval

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/klauspost/compress/zstd"
	fedoramodels "github.com/vulsio/goval-dictionary/models/fedora"
)

// The Fedora samples are Fedora 45's x86_64 repomd.xml and its updateinfo,
// trimmed to two security updates and a bugfix (testdata/feeds/README.md).
// x86_64 and aarch64 publish the same updateinfo; the test serves aarch64's
// gzip-compressed, x86_64's zstd-compressed as published, so both decoders
// run.

// The reference the test makes unreliable, and the Bugzilla answers that
// then supply its CVE ID. The Bugzilla XML is made up for the test.
const (
	fedoraUnreliableBug   = "2561819"
	fedoraUnreliableTitle = `title="CVE-2026-113650 prometheus: sanitize-html: Denial of Service via unbounded recursion in iframe tag processing [fedora-all]"`
	fedoraVariousFlaws    = `title="CVE-2026-113650, CVE-2026-113651, ... various flaws [fedora-all]"`
	fedoraBlockedBug      = "9000001"
	fedoraBugzillaCVE     = "CVE-2026-999999"
)

// fedoraServer serves the samples for release rel under root ("pub" or
// "archive"), and Bugzilla. It records every path asked for.
type fedoraServer struct {
	*httptest.Server
	mu    sync.Mutex
	paths []string
}

func (s *fedoraServer) asked() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.paths)
}

func newFedoraServer(t *testing.T, root, rel string) *fedoraServer {
	t.Helper()
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join("testdata", "feeds", "fedora", name)) //nolint:gosec // G304: a test-chosen name under testdata/
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	repomd := read("repomd.xml")
	uinfo := bytes.Replace(read("updateinfo.xml"), []byte(fedoraUnreliableTitle), []byte(fedoraVariousFlaws), 1)
	if bytes.Contains(uinfo, []byte(fedoraUnreliableTitle)) || !bytes.Contains(uinfo, []byte(fedoraVariousFlaws)) {
		t.Fatal("the unreliable title was not put in")
	}
	const zstHref = "repodata/26cf3e9a71e58adc4712d111e31c8a405f20a20e099658638b6c7d431ede003b-updateinfo.xml.zst"
	gzHref := strings.TrimSuffix(zstHref, ".zst") + ".gz"

	var zst, gz bytes.Buffer
	zw, err := zstd.NewWriter(&zst)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = zw.Write(uinfo)
	_ = zw.Close()
	gw := gzip.NewWriter(&gz)
	_, _ = gw.Write(uinfo)
	_ = gw.Close()

	files := map[string][]byte{
		"/" + root + "/" + rel + "/Everything/x86_64/repodata/repomd.xml":  repomd,
		"/" + root + "/" + rel + "/Everything/x86_64/" + zstHref:           zst.Bytes(),
		"/" + root + "/" + rel + "/Everything/aarch64/repodata/repomd.xml": bytes.Replace(repomd, []byte(zstHref), []byte(gzHref), 1),
		"/" + root + "/" + rel + "/Everything/aarch64/" + gzHref:           gz.Bytes(),
	}
	s := &fedoraServer{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.paths = append(s.paths, r.URL.Path)
		s.mu.Unlock()
		if r.URL.Path == "/bugzilla" {
			switch r.URL.Query().Get("id") {
			case fedoraUnreliableBug:
				_, _ = w.Write([]byte("<bugzilla><bug><blocked>" + fedoraBlockedBug + "</blocked></bug></bugzilla>"))
			case fedoraBlockedBug:
				_, _ = w.Write([]byte("<bugzilla><bug><alias>" + fedoraBugzillaCVE + "</alias></bug></bugzilla>"))
			default:
				http.NotFound(w, r)
			}
			return
		}
		if b, ok := files[r.URL.Path]; ok {
			_, _ = w.Write(b)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(s.Close)

	saved := []string{fedoraPubUpdateURL, fedoraArchiveUpdateURL, fedoraBugZillaURL}
	fedoraPubUpdateURL = s.URL + "/pub/%s/Everything/%s/repodata/repomd.xml"
	fedoraArchiveUpdateURL = s.URL + "/archive/%s/Everything/%s/repodata/repomd.xml"
	fedoraBugZillaURL = s.URL + "/bugzilla?ctype=xml&id=%s"
	t.Cleanup(func() { fedoraPubUpdateURL, fedoraArchiveUpdateURL, fedoraBugZillaURL = saved[0], saved[1], saved[2] })
	return s
}

// fedoraFetch is fedora's real fetch step, pointed at a fedoraServer.
func fedoraFetch(rel string) (Fetched, error) {
	m, err := fetchFedora([]string{rel})
	if err != nil {
		return Fetched{}, err
	}
	return Fetched{Fedora: m[rel]}, nil
}

// Spec oval-source, "Fedora releases load without the Modular repository":
// the Everything repository of both arches is read, Modular never is; only
// security updates are kept, each once, with packages deduplicated across
// arches and CVE IDs from the reference titles, or from Bugzilla for an
// unreliable title.
func TestFedoraFetch(t *testing.T) {
	srv := newFedoraServer(t, "pub", "45")
	got, err := fetchFedora([]string{"45"})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range srv.asked() {
		if strings.Contains(p, "Modular") {
			t.Errorf("asked for %s; the Modular repository must not be read", p)
		}
	}
	for _, arch := range []string{"x86_64", "aarch64"} {
		if !slices.Contains(srv.asked(), "/pub/45/Everything/"+arch+"/repodata/repomd.xml") {
			t.Errorf("did not read the %s repomd.xml", arch)
		}
	}
	if len(got) != 1 || got["45"] == nil {
		t.Fatalf("releases = %v, want 45 only", keysOf(got))
	}
	byID := map[string]fedoramodels.UpdateInfo{}
	for _, u := range got["45"].UpdateList {
		if _, dup := byID[u.ID]; dup {
			t.Errorf("update %s appears twice", u.ID)
		}
		byID[u.ID] = u
	}
	if len(byID) != 2 || byID["FEDORA-2026-00ee6c9786"].ID != "" {
		t.Errorf("updates %v, want the two security updates only", keysOf(byID))
	}

	// Both arches list the same packages; they merge into one set.
	sample, err := os.ReadFile(filepath.Join("testdata", "feeds", "fedora", "updateinfo.xml"))
	if err != nil {
		t.Fatal(err)
	}
	for id, u := range byID {
		names := map[string]bool{}
		for _, p := range u.Packages {
			if names[p.Filename] {
				t.Errorf("%s: package %s twice", id, p.Filename)
			}
			names[p.Filename] = true
		}
		if want := packagesInSample(t, sample, id); len(names) != want {
			t.Errorf("%s: %d packages, want the sample's %d", id, len(names), want)
		}
	}

	prom := byID["FEDORA-2026-17a53eb219"]
	if !slices.Contains(prom.CVEIDs, fedoraBugzillaCVE) {
		t.Errorf("CVE IDs %v lack %s from Bugzilla", prom.CVEIDs, fedoraBugzillaCVE)
	}
	if slices.Contains(prom.CVEIDs, "CVE-2026-113650") {
		t.Errorf("CVE IDs %v hold the unreliable title's ID", prom.CVEIDs)
	}
	if !slices.Contains(prom.CVEIDs, "CVE-2026-113654") {
		t.Errorf("CVE IDs %v lack a reliable title's ID", prom.CVEIDs)
	}
	if !slices.Contains(srv.asked(), "/bugzilla") {
		t.Error("Bugzilla was not asked")
	}
}

// A release below 42 reads the archive, as upstream's request builder does.
func TestFedoraFetchArchive(t *testing.T) {
	srv := newFedoraServer(t, "archive", "41")
	got, err := fetchFedora([]string{"41"})
	if err != nil {
		t.Fatal(err)
	}
	if got["41"] == nil || len(got["41"].UpdateList) != 2 {
		t.Fatalf("release 41: %+v, want the two security updates", got["41"])
	}
	for _, p := range srv.asked() {
		if strings.HasPrefix(p, "/pub/") {
			t.Errorf("asked for %s; release 41 is archived", p)
		}
	}
}

// A missing repository fails the fetch.
func TestFedoraFetchMissing(t *testing.T) {
	newFedoraServer(t, "pub", "45")
	if _, err := fetchFedora([]string{"44"}); err == nil {
		t.Fatal("fetching a release the server lacks succeeded")
	}
}

// TEST-009, Fedora: the build of the fetched release is one root fedora/45.
func TestBuildFedora(t *testing.T) {
	newFedoraServer(t, "pub", "45")
	got, err := fetchFedora([]string{"45"})
	if err != nil {
		t.Fatal(err)
	}
	roots, err := buildFedora("45", Fetched{Fedora: got["45"]})
	if err != nil {
		t.Fatal(err)
	}
	if len(roots) != 1 || roots[0].Family != "fedora" || roots[0].OSVersion != "45" {
		t.Fatalf("roots = %+v, want one fedora/45", summarize(roots))
	}
	golden(t, "build/fedora", summarize(roots))

	if roots, err := buildFedora("45", Fetched{}); err != nil || len(roots) != 0 {
		t.Errorf("nothing fetched: roots, err = %+v, %v; want none", roots, err)
	}
}

// packagesInSample counts the distinct package file names of update id in
// the sample updateinfo.
func packagesInSample(t *testing.T, sample []byte, id string) int {
	t.Helper()
	i := bytes.Index(sample, []byte("<id>"+id+"</id>"))
	if i < 0 {
		t.Fatalf("sample lacks %s", id)
	}
	block := sample[i:]
	if end := bytes.Index(block, []byte("</update>")); end >= 0 {
		block = block[:end]
	}
	names := map[string]bool{}
	for _, part := range bytes.Split(block, []byte("<filename>"))[1:] {
		names[string(part[:bytes.Index(part, []byte("</filename>"))])] = true
	}
	return len(names)
}

func keysOf[V any](m map[string]V) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	slices.Sort(ks)
	return ks
}
