package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/ingest/ingesttest"
	"github.com/d-bryan/vulnfeed/internal/store"
)

// withSources makes the binary know srcs for the duration of a test.
func withSources(t *testing.T, srcs ...ingest.Source) {
	t.Helper()
	saved := newSources
	newSources = func(config.Config) []ingest.Source { return srcs }
	t.Cleanup(func() { newSources = saved })
}

// Nothing listens on port 1; connect_timeout bounds the attempt.
const unreachableIngestDSN = "postgres://vulnfeed_ingest:s3cret@127.0.0.1:1/vulnfeed?connect_timeout=2" //nolint:gosec // G101: a fake password the test checks never leaks

// Spec service-cli, "Ingest accepts a known source": scenario "Unknown source".
func TestIngestUnknownSourceListsCve(t *testing.T) {
	code, _, stderr := runCLI(t, "ingest", "nope")
	if code != 2 {
		t.Fatalf("exit code = %d, want 2; stderr:\n%s", code, stderr)
	}
	if !strings.Contains(stderr, `"nope"`) || !strings.Contains(stderr, "unknown source") ||
		!strings.Contains(stderr, "known sources: cve") {
		t.Errorf("stderr should name nope as an unknown source and list cve:\n%s", stderr)
	}
}

// Spec service-cli, "Ingest accepts a known source": scenario "CVE is
// accepted". The argument passes validation and ingest goes on to take the
// source's lock in storage.dir. cve is a file source, so the database is
// never prepared; a storage.dir under a regular file cannot be created, so
// the run stops there (exit 1, not the usage code 2) before any download.
func TestIngestCveAccepted(t *testing.T) {
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", unreachableIngestDSN)
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VULNFEED_STORAGE_DIR", filepath.Join(file, "data"))
	code, _, stderr := runCLI(t, "ingest", "cve")
	if code != 1 || !strings.Contains(stderr, "storage.dir") || strings.Contains(stderr, "preparing database") {
		t.Fatalf("exit code = %d, want 1 from storage.dir without preparing the database; stderr:\n%s", code, stderr)
	}
}

// Spec service-cli, "Ingest accepts a known source": scenario "All is
// accepted" (the run includes cve).
func TestIngestAllIncludesCve(t *testing.T) {
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	targets, err := plan(newSources(cfg), ingest.All, ingest.Selection{})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tg := range targets {
		names = append(names, tg.src.Name())
	}
	if !slices.Contains(names, "cve") {
		t.Errorf("ingest all plans %v, want cve among them", names)
	}
}

// Spec service-cli, "Ingest accepts a known source": scenario "Unknown
// source" lists both cve and cpe.
func TestIngestUnknownSourceListsCpe(t *testing.T) {
	code, _, stderr := runCLI(t, "ingest", "nope")
	if code != 2 || !strings.Contains(stderr, `"nope"`) || !strings.Contains(stderr, "known sources: cve, cpe") {
		t.Fatalf("exit code = %d, want 2 naming nope and listing cve, cpe; stderr:\n%s", code, stderr)
	}
}

// Spec service-cli, "Ingest accepts a known source": scenario "CPE is
// accepted". The argument passes validation and ingest goes on to take the
// source's lock in storage.dir. cpe is a file source, so the database is
// never prepared; a storage.dir under a regular file cannot be created, so
// the run stops there (exit 1, not the usage code 2) before any download.
func TestIngestCpeAccepted(t *testing.T) {
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", unreachableIngestDSN)
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VULNFEED_STORAGE_DIR", filepath.Join(file, "data"))
	code, _, stderr := runCLI(t, "ingest", "cpe")
	if code != 1 || !strings.Contains(stderr, "storage.dir") || strings.Contains(stderr, "preparing database") {
		t.Fatalf("exit code = %d, want 1 from storage.dir without preparing the database; stderr:\n%s", code, stderr)
	}
}

// Spec service-cli, scenario "All is accepted": the run includes cve, then
// cpe, then oval, then msrc.
func TestIngestAllOrder(t *testing.T) {
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	targets, err := plan(newSources(cfg), ingest.All, ingest.Selection{})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tg := range targets {
		names = append(names, tg.src.Name())
	}
	if !slices.Equal(names, []string{"cve", "cpe", "oval", "msrc"}) {
		t.Errorf("ingest all plans %v, want [cve cpe oval msrc]", names)
	}
}

// Spec service-cli, "Ingest accepts a known source": scenario "Unknown
// source" lists every known source.
func TestIngestUnknownSourceListsAll(t *testing.T) {
	code, _, stderr := runCLI(t, "ingest", "nope")
	if code != 2 || !strings.Contains(stderr, `"nope"`) || !strings.Contains(stderr, "known sources: cve, cpe, oval, msrc") {
		t.Fatalf("exit code = %d, want 2 naming nope and listing cve, cpe, oval, msrc; stderr:\n%s", code, stderr)
	}
}

// Spec service-cli, "Ingest accepts a known source": scenario "OVAL is
// accepted"; and spec oval-source, "OVAL release items": scenarios "One
// family" and "One release".
func TestIngestOvalSelection(t *testing.T) {
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		sel  ingest.Selection
		want []string
	}{
		{ingest.Selection{Family: "debian", Release: "12"}, []string{"debian/12"}},
		{ingest.Selection{Family: "alpine"}, []string{"alpine/3.24", "alpine/3.23"}},
		{ingest.Selection{Family: "redhat", Release: "9"}, []string{"redhat/9"}},
	} {
		targets, err := plan(newSources(cfg), "oval", tc.sel)
		if err != nil {
			t.Fatalf("%+v: %v", tc.sel, err)
		}
		if len(targets) != 1 || targets[0].src.Name() != "oval" {
			t.Fatalf("%+v: planned %d targets, want oval only", tc.sel, len(targets))
		}
		var got []string
		for _, it := range targets[0].items {
			got = append(got, it.String())
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%+v: items %v, want %v", tc.sel, got, tc.want)
		}
	}

	// Spec oval-source, "OVAL release items": scenario "Default run".
	targets, err := plan(newSources(cfg), "oval", ingest.Selection{})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(targets[0].items); n != 18 {
		t.Errorf("ingest oval plans %d items, want 18", n)
	}
}

// Spec service-cli, "Ingest accepts a known source": scenario "OVAL release
// of another family".
func TestIngestOvalReleaseOfAnotherFamily(t *testing.T) {
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", unreachableIngestDSN)
	code, _, stderr := runCLI(t, "ingest", "oval", "--family", "debian", "--release", "24.04")
	if code != 2 || !strings.Contains(stderr, "no item of source oval matches the selection") {
		t.Fatalf("exit code = %d, want 2 saying no item of source oval matches; stderr:\n%s", code, stderr)
	}
}

// Spec cpe-source, "CPE feeds": jvn is off by default, so selecting it is a
// usage error naming its switch.
func TestIngestCpeJvnDisabled(t *testing.T) {
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", unreachableIngestDSN)
	code, _, stderr := runCLI(t, "ingest", "cpe", "--feed", "jvn")
	if code != 2 || !strings.Contains(stderr, "disabled") || !strings.Contains(stderr, "sources.cpe.jvn") {
		t.Fatalf("exit code = %d, want 2 naming sources.cpe.jvn as disabled; stderr:\n%s", code, stderr)
	}
}

// An unknown source lists the known ones.
func TestIngestUnknownSourceListsKnown(t *testing.T) {
	withSources(t, ingesttest.New("fake", ingesttest.Feeds("a")))
	code, _, stderr := runCLI(t, "ingest", "cve")
	if code != 2 || !strings.Contains(stderr, "known sources: fake") {
		t.Fatalf("exit code = %d, want 2 listing fake; stderr:\n%s", code, stderr)
	}
}

// Spec database-setup, "Ingest prepares the database before loading a
// source": database unreachable.
func TestIngestPreparesBeforeSource(t *testing.T) {
	withSources(t, ingesttest.New("testsrc", ingesttest.Feeds("a")))
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", unreachableIngestDSN)
	code, _, stderr := runCLI(t, "ingest", "testsrc")
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stderr:\n%s", code, stderr)
	}
	for _, want := range []string{"host=127.0.0.1", "user=vulnfeed_ingest"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr should contain %q:\n%s", want, stderr)
		}
	}
	if strings.Contains(stderr, "s3cret") {
		t.Errorf("stderr leaks the password:\n%s", stderr)
	}
}

// An unknown source is rejected before any database work.
func TestIngestUnknownSourceSkipsDatabase(t *testing.T) {
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", unreachableIngestDSN)
	code, _, stderr := runCLI(t, "ingest", "nope")
	if code != 2 {
		t.Fatalf("exit code = %d, want 2; stderr:\n%s", code, stderr)
	}
	if strings.Contains(stderr, "prepare database") || strings.Contains(stderr, "127.0.0.1") {
		t.Errorf("ingest touched the database for an unknown source:\n%s", stderr)
	}
}

// Spec service-cli: missing source argument.
func TestIngestMissingArg(t *testing.T) {
	code, _, stderr := runCLI(t, "ingest")
	if code != 2 || !strings.Contains(stderr, "Usage:") {
		t.Fatalf("exit code = %d, want 2 with usage; stderr:\n%s", code, stderr)
	}
}

// Spec service-cli, scenario "All is accepted": the argument passes
// validation and ingest goes on to run every source. Every source is a file
// source, so the database is never prepared; a storage.dir under a regular
// file cannot be created, so each source's run stops at its lock (exit 1,
// not the usage code 2) before any download.
func TestIngestAllAccepted(t *testing.T) {
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", unreachableIngestDSN)
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VULNFEED_STORAGE_DIR", filepath.Join(file, "data"))
	code, _, stderr := runCLI(t, "ingest", "all")
	if code != 1 || !strings.Contains(stderr, "storage.dir") || strings.Contains(stderr, "preparing database") {
		t.Fatalf("exit code = %d, want 1 from storage.dir without preparing the database; stderr:\n%s", code, stderr)
	}
}

// Spec service-cli, scenario "Flag with all".
func TestIngestAllWithFlags(t *testing.T) {
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", unreachableIngestDSN)
	code, _, stderr := runCLI(t, "ingest", "all", "--feed", "nvd")
	if code != 2 || !strings.Contains(stderr, "need a single source") {
		t.Fatalf("exit code = %d, want 2 saying flags need a single source; stderr:\n%s", code, stderr)
	}
}

// Spec service-cli, scenario "Unknown feed".
func TestIngestUnknownFeed(t *testing.T) {
	withSources(t, ingesttest.New("fake", ingesttest.Feeds("a", "b")))
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", unreachableIngestDSN)
	code, _, stderr := runCLI(t, "ingest", "fake", "--feed", "z")
	if code != 2 || !strings.Contains(stderr, `"z"`) || !strings.Contains(stderr, "a, b") {
		t.Fatalf("exit code = %d, want 2 naming z and listing a, b; stderr:\n%s", code, stderr)
	}
}

// Spec service-cli, scenario "Disabled item selected".
func TestIngestDisabledFeed(t *testing.T) {
	f := ingesttest.New("fake", ingesttest.Feeds("a", "c"))
	f.Disable("c")
	withSources(t, f)
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", unreachableIngestDSN)
	code, _, stderr := runCLI(t, "ingest", "fake", "--feed", "c")
	if code != 2 || !strings.Contains(stderr, "disabled") || !strings.Contains(stderr, "sources.fake.c") {
		t.Fatalf("exit code = %d, want 2 naming sources.fake.c as disabled; stderr:\n%s", code, stderr)
	}
}

// Spec msrc-source, "MSRC item": scenario "Selection flag". msrc has one
// item, so every selection flag is a usage error, checked before the
// database is touched.
func TestIngestMsrcFeedFlag(t *testing.T) {
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", unreachableIngestDSN)
	for _, flag := range []string{"--feed", "--family", "--release"} {
		code, _, stderr := runCLI(t, "ingest", "msrc", flag, "vulnerability")
		if code != 2 || !strings.Contains(stderr, "source msrc does not use "+flag) {
			t.Errorf("%s: exit code = %d, want 2 saying msrc does not use %s; stderr:\n%s", flag, code, flag, stderr)
		}
	}
}

// Spec msrc-source, "MSRC item": scenario "Ingest MSRC". The argument passes
// validation and ingest goes on to take the source's lock in storage.dir.
// msrc is a file source, so the database is never prepared; a storage.dir
// under a regular file cannot be created, so the run stops there (exit 1,
// not the usage code 2) before any download.
func TestIngestMsrcAccepted(t *testing.T) {
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", unreachableIngestDSN)
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VULNFEED_STORAGE_DIR", filepath.Join(file, "data"))
	code, _, stderr := runCLI(t, "ingest", "msrc")
	if code != 1 || !strings.Contains(stderr, "storage.dir") || strings.Contains(stderr, "preparing database") {
		t.Fatalf("exit code = %d, want 1 from storage.dir without preparing the database; stderr:\n%s", code, stderr)
	}
}

// The selection flags appear in the ingest help.
func TestIngestHelpListsFlags(t *testing.T) {
	code, stdout, _ := runCLI(t, "ingest", "--help")
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	for _, f := range []string{"--feed", "--family", "--release", "all"} {
		if !strings.Contains(stdout, f) {
			t.Errorf("ingest --help does not mention %s:\n%s", f, stdout)
		}
	}
}

// noOvalReleases writes a config file that empties all nine OVAL release
// lists, which turns oval off (BR-003), and returns its path.
func noOvalReleases(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	body := `sources:
  oval:
    debian: []
    ubuntu: []
    alpine: []
    redhat: []
    oracle: []
    amazon: []
    fedora: []
    suse:
      suse-enterprise-server: []
      opensuse-leap: []
`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// Spec ingest-runs, "Ingest all": scenario "A source with no configured
// item does not stop the others" (CR-001): with every OVAL list empty,
// `ingest all` plans oval with no item and the other sources as usual.
func TestIngestAllOvalWithoutReleases(t *testing.T) {
	cfg, err := config.Load(noOvalReleases(t))
	if err != nil {
		t.Fatal(err)
	}
	targets, err := plan(newSources(cfg), ingest.All, ingest.Selection{})
	if err != nil {
		t.Fatalf("plan(all) = %v, want no error", err)
	}
	var names []string
	for _, tg := range targets {
		names = append(names, tg.src.Name())
		if n := len(tg.items); (tg.src.Name() == "oval") != (n == 0) {
			t.Errorf("%s plans %d items", tg.src.Name(), n)
		}
	}
	if !slices.Equal(names, []string{"cve", "cpe", "oval", "msrc"}) {
		t.Errorf("ingest all plans %v, want [cve cpe oval msrc]", names)
	}
}

// Spec ingest-runs, "A source with no configured item has nothing to
// ingest": scenario "Selection flag for a source with no configured item".
func TestIngestOvalFlagWithoutReleases(t *testing.T) {
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", unreachableIngestDSN)
	code, _, stderr := runCLI(t, "--config", noOvalReleases(t), "ingest", "oval", "--family", "debian")
	if code != 2 || !strings.Contains(stderr, "source oval has no configured item") {
		t.Fatalf("exit code = %d, want 2 saying source oval has no configured item; stderr:\n%s", code, stderr)
	}
}

// A run of file sources alone does not touch PostgreSQL (unreachable here):
// it publishes under storage.dir, and the generation records the version
// `vulnfeed version` reports.
func TestIngestFileSourceSkipsDatabase(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("VULNFEED_STORAGE_DIR", dir)
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", unreachableIngestDSN)
	withSources(t, ingesttest.NewFileFake(ingesttest.Feeds("a")))
	code, _, stderr := runCLI(t, "ingest", ingesttest.FileName)
	if code != 0 || strings.Contains(stderr, "preparing database") {
		t.Fatalf("exit code = %d, want 0 without preparing the database; stderr:\n%s", code, stderr)
	}
	m, err := store.Current(t.Context(), dir, ingesttest.FileName, "a")
	if err != nil {
		t.Fatal(err)
	}
	if want := codeVersion(); m.CodeVersion != want {
		t.Errorf("published CodeVersion = %q, want %q", m.CodeVersion, want)
	}
}
