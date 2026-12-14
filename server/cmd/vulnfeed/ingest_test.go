package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/d-bryan/vulnfeed/server/internal/config"
	"github.com/d-bryan/vulnfeed/server/internal/ingest"
	"github.com/d-bryan/vulnfeed/server/internal/ingest/ingesttest"
	"github.com/d-bryan/vulnfeed/server/internal/source/cpe"
	"github.com/d-bryan/vulnfeed/server/internal/source/cve"
	"github.com/d-bryan/vulnfeed/server/internal/source/msrc"
	"github.com/d-bryan/vulnfeed/server/internal/source/msrc/msrctest"
	"github.com/d-bryan/vulnfeed/server/internal/source/oval"
	"github.com/d-bryan/vulnfeed/server/internal/store"
)

// withSources makes the binary know srcs for the duration of a test.
func withSources(t *testing.T, srcs ...ingest.Source) {
	t.Helper()
	saved := newSources
	newSources = func(config.Config) []ingest.Source { return srcs }
	t.Cleanup(func() { newSources = saved })
}

// useStorageDir points storage.dir at a new empty directory for the rest of
// the test, so no test sees another's locks or status files, and returns it.
func useStorageDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("VULNFEED_STORAGE_DIR", dir)
	return dir
}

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
// source's lock in storage.dir. A storage.dir under a regular file cannot be
// created, so the run stops there (exit 1, not the usage code 2) before any
// download.
func TestIngestCveAccepted(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VULNFEED_STORAGE_DIR", filepath.Join(file, "data"))
	code, _, stderr := runCLI(t, "ingest", "cve")
	if code != 1 || !strings.Contains(stderr, "storage.dir") {
		t.Fatalf("exit code = %d, want 1 from storage.dir; stderr:\n%s", code, stderr)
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
// source's lock in storage.dir. A storage.dir under a regular file cannot be
// created, so the run stops there (exit 1, not the usage code 2) before any
// download.
func TestIngestCpeAccepted(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VULNFEED_STORAGE_DIR", filepath.Join(file, "data"))
	code, _, stderr := runCLI(t, "ingest", "cpe")
	if code != 1 || !strings.Contains(stderr, "storage.dir") {
		t.Fatalf("exit code = %d, want 1 from storage.dir; stderr:\n%s", code, stderr)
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
	code, _, stderr := runCLI(t, "ingest", "oval", "--family", "debian", "--release", "24.04")
	if code != 2 || !strings.Contains(stderr, "no item of source oval matches the selection") {
		t.Fatalf("exit code = %d, want 2 saying no item of source oval matches; stderr:\n%s", code, stderr)
	}
}

// Spec cpe-source, "CPE feeds": jvn is off by default, so selecting it is a
// usage error naming its switch.
func TestIngestCpeJvnDisabled(t *testing.T) {
	code, _, stderr := runCLI(t, "ingest", "cpe", "--feed", "jvn")
	if code != 2 || !strings.Contains(stderr, "disabled") || !strings.Contains(stderr, "sources.cpe.jvn") {
		t.Fatalf("exit code = %d, want 2 naming sources.cpe.jvn as disabled; stderr:\n%s", code, stderr)
	}
}

// An unknown source lists the known ones.
func TestIngestUnknownSourceListsKnown(t *testing.T) {
	withSources(t, ingesttest.NewFileFake(ingesttest.Feeds("a")))
	code, _, stderr := runCLI(t, "ingest", "cve")
	if code != 2 || !strings.Contains(stderr, "known sources: msrc") {
		t.Fatalf("exit code = %d, want 2 listing msrc; stderr:\n%s", code, stderr)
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
// validation and ingest goes on to run every source. A storage.dir under a
// regular file cannot be created, so each source's run stops at its lock
// (exit 1, not the usage code 2) before any download.
func TestIngestAllAccepted(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VULNFEED_STORAGE_DIR", filepath.Join(file, "data"))
	code, _, stderr := runCLI(t, "ingest", "all")
	if code != 1 || !strings.Contains(stderr, "storage.dir") {
		t.Fatalf("exit code = %d, want 1 from storage.dir; stderr:\n%s", code, stderr)
	}
}

// Spec service-cli, scenario "Flag with all".
func TestIngestAllWithFlags(t *testing.T) {
	code, _, stderr := runCLI(t, "ingest", "all", "--feed", "nvd")
	if code != 2 || !strings.Contains(stderr, "need a single source") {
		t.Fatalf("exit code = %d, want 2 saying flags need a single source; stderr:\n%s", code, stderr)
	}
}

// Spec service-cli, scenario "Unknown feed".
func TestIngestUnknownFeed(t *testing.T) {
	withSources(t, ingesttest.NewFileFake(ingesttest.Feeds("a", "b")))
	code, _, stderr := runCLI(t, "ingest", ingesttest.FileName, "--feed", "z")
	if code != 2 || !strings.Contains(stderr, `"z"`) || !strings.Contains(stderr, "a, b") {
		t.Fatalf("exit code = %d, want 2 naming z and listing a, b; stderr:\n%s", code, stderr)
	}
}

// Spec service-cli, scenario "Disabled item selected".
func TestIngestDisabledFeed(t *testing.T) {
	f := ingesttest.NewFileFake(ingesttest.Feeds("a", "c"))
	f.Disable("c")
	withSources(t, f)
	code, _, stderr := runCLI(t, "ingest", ingesttest.FileName, "--feed", "c")
	if code != 2 || !strings.Contains(stderr, "disabled") || !strings.Contains(stderr, "sources.msrc.c") {
		t.Fatalf("exit code = %d, want 2 naming sources.msrc.c as disabled; stderr:\n%s", code, stderr)
	}
}

// Spec msrc-source, "MSRC item": scenario "Selection flag". msrc has one
// item, so every selection flag is a usage error, checked before storage.dir
// is touched.
func TestIngestMsrcFeedFlag(t *testing.T) {
	for _, flag := range []string{"--feed", "--family", "--release"} {
		code, _, stderr := runCLI(t, "ingest", "msrc", flag, "vulnerability")
		if code != 2 || !strings.Contains(stderr, "source msrc does not use "+flag) {
			t.Errorf("%s: exit code = %d, want 2 saying msrc does not use %s; stderr:\n%s", flag, code, flag, stderr)
		}
	}
}

// Spec msrc-source, "MSRC item": scenario "Ingest MSRC". The argument passes
// validation and ingest goes on to take the source's lock in storage.dir. A
// storage.dir under a regular file cannot be created, so the run stops there
// (exit 1, not the usage code 2) before any download.
func TestIngestMsrcAccepted(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VULNFEED_STORAGE_DIR", filepath.Join(file, "data"))
	code, _, stderr := runCLI(t, "ingest", "msrc")
	if code != 1 || !strings.Contains(stderr, "storage.dir") {
		t.Fatalf("exit code = %d, want 1 from storage.dir; stderr:\n%s", code, stderr)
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
	code, _, stderr := runCLI(t, "--config", noOvalReleases(t), "ingest", "oval", "--family", "debian")
	if code != 2 || !strings.Contains(stderr, "source oval has no configured item") {
		t.Fatalf("exit code = %d, want 2 saying source oval has no configured item; stderr:\n%s", code, stderr)
	}
}

// A run publishes under storage.dir, and the generation records the version
// `vulnfeed version` reports.
func TestIngestPublishesCodeVersion(t *testing.T) {
	dir := useStorageDir(t)
	withSources(t, ingesttest.NewFileFake(ingesttest.Feeds("a")))
	code, _, stderr := runCLI(t, "ingest", ingesttest.FileName)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr:\n%s", code, stderr)
	}
	m, err := store.Current(t.Context(), dir, ingesttest.FileName, "a")
	if err != nil {
		t.Fatal(err)
	}
	if want := codeVersion(); m.CodeVersion != want {
		t.Errorf("published CodeVersion = %q, want %q", m.CodeVersion, want)
	}
}

// Spec service-cli, "Exit codes": scenario "Partial success".
func TestIngestPartialExit3(t *testing.T) {
	useStorageDir(t)
	f := ingesttest.NewFileFake(ingesttest.Feeds("a", "b"))
	f.Fail("b", errors.New("feed missing"))
	withSources(t, f)
	if code, _, stderr := runCLI(t, "ingest", ingesttest.FileName); code != 3 {
		t.Fatalf("exit code = %d, want 3; stderr:\n%s", code, stderr)
	}
}

// Spec service-cli, "Exit codes": scenario "Every item fails".
func TestIngestAllFailExit1(t *testing.T) {
	useStorageDir(t)
	f := ingesttest.NewFileFake(ingesttest.Feeds("a", "b"))
	f.Fail("a", errors.New("feed missing"))
	f.Fail("b", errors.New("feed missing"))
	withSources(t, f)
	if code, _, stderr := runCLI(t, "ingest", ingesttest.FileName); code != 1 {
		t.Fatalf("exit code = %d, want 1; stderr:\n%s", code, stderr)
	}
}

// Spec service-cli, "Exit codes": scenario "Source busy"; spec ingest-runs,
// scenario "Second run of the same source" (TEST-016).
func TestIngestBusyExit1(t *testing.T) {
	dir := useStorageDir(t)
	holder := ingesttest.NewFileFake(ingesttest.Feeds("a"))
	started, release := holder.Hold("a")
	done := make(chan struct{})
	go func() {
		defer close(done)
		items, _ := ingest.Select(holder, ingest.Selection{})
		_, _ = ingest.Run(context.Background(), holder, items,
			ingest.Options{StorageDir: dir, Logger: slog.New(slog.DiscardHandler)})
	}()
	defer func() { release(); <-done }()
	select {
	case <-started:
	case <-time.After(30 * time.Second):
		t.Fatal("holder never started")
	}

	second := ingesttest.NewFileFake(ingesttest.Feeds("a"))
	withSources(t, second)
	code, _, stderr := runCLI(t, "ingest", ingesttest.FileName)
	if code != 1 || !strings.Contains(stderr, "already being ingested") {
		t.Fatalf("exit code = %d, want 1 saying the source is busy; stderr:\n%s", code, stderr)
	}
	if len(second.Loaded()) != 0 {
		t.Errorf("the busy run loaded %v", second.Loaded())
	}
}

// Spec ingest-runs, "Ingest all": scenario "No sources known".
func TestIngestAllNoSources(t *testing.T) {
	useStorageDir(t)
	withSources(t) // a binary that knows no source
	code, _, stderr := runCLI(t, "ingest", "all")
	if code != 0 || !strings.Contains(stderr, "nothing to ingest") {
		t.Fatalf("exit code = %d, want 0 with \"nothing to ingest\"; stderr:\n%s", code, stderr)
	}
}

// Spec ingest-runs, "Ingest all": a failed source does not stop the others,
// and the run exits 3. The busy case is TestIngestAllBusySourceExit3.
func TestIngestAllRunsEverySource(t *testing.T) {
	useStorageDir(t)
	s := ingesttest.NewNamedFileFake("cpe", ingesttest.Feeds("a"))
	u := ingesttest.NewNamedFileFake("oval", ingesttest.Feeds("a"))
	s.Fail("a", errors.New("feed missing"))
	withSources(t, s, u)
	code, _, stderr := runCLI(t, "ingest", "all")
	if code != 3 {
		t.Fatalf("exit code = %d, want 3 (cpe failed, oval loaded); stderr:\n%s", code, stderr)
	}
	if len(u.Loaded()) != 1 {
		t.Errorf("oval loaded %v after cpe failed", u.Loaded())
	}
}

// Spec ingest-runs, "Ingest all": scenario "A busy source does not stop the
// others" (CR-020; strengthen-test-suite design D2). Another holder has
// cpe's file lock, as a concurrent run would: ingest all skips cpe, still
// loads cve before it and oval after it, and exits 3 (Q-002).
func TestIngestAllBusySourceExit3(t *testing.T) {
	holder, ok, err := store.TryLock(useStorageDir(t), "cpe")
	if err != nil || !ok {
		t.Fatalf("TryLock = %v, %v", ok, err)
	}
	t.Cleanup(func() { _ = holder.Unlock() })

	first := ingesttest.NewNamedFileFake("cve", ingesttest.Feeds("a"))
	busy := ingesttest.NewNamedFileFake("cpe", ingesttest.Feeds("a"))
	last := ingesttest.NewNamedFileFake("oval", ingesttest.Feeds("a"))
	withSources(t, first, busy, last)
	code, _, stderr := runCLI(t, "ingest", "all")
	if code != 3 {
		t.Fatalf("exit code = %d, want 3 (cve and oval loaded, cpe busy); stderr:\n%s", code, stderr)
	}
	if !slices.Equal(first.Loaded(), []string{"a"}) || !slices.Equal(last.Loaded(), []string{"a"}) {
		t.Errorf("loaded: cve %v, oval %v; want [a] each", first.Loaded(), last.Loaded())
	}
	if len(busy.Loaded()) != 0 {
		t.Errorf("busy cpe loaded %v", busy.Loaded())
	}

	const busyMsg = "source is already being ingested by another run; nothing loaded"
	var events []string
	for line := range strings.SplitSeq(stderr, "\n") {
		var l struct{ Msg, Source string }
		if json.Unmarshal([]byte(line), &l) != nil {
			continue
		}
		if l.Msg == "item loaded" || l.Msg == busyMsg {
			events = append(events, l.Source+": "+l.Msg)
		}
	}
	if want := []string{"cve: item loaded", "cpe: " + busyMsg, "oval: item loaded"}; !slices.Equal(events, want) {
		t.Errorf("events in order = %q, want %q; stderr:\n%s", events, want, stderr)
	}
}

// Spec service-cli, scenario "Selected feed only".
func TestIngestSelectedFeedOnly(t *testing.T) {
	useStorageDir(t)
	f := ingesttest.NewFileFake(ingesttest.Feeds("a", "b"))
	withSources(t, f)
	if code, _, stderr := runCLI(t, "ingest", ingesttest.FileName, "--feed", "b"); code != 0 {
		t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
	}
	if got := f.Loaded(); !slices.Equal(got, []string{"b"}) {
		t.Errorf("loaded %v, want [b]", got)
	}
}

// Spec ingest-runs, "Source upstream settings are set by ingest only": each
// planned source's own settings are applied once, before its first item
// loads, with a single source and with all (add-cve-module design D2).
func TestIngestAppliesSourceSettings(t *testing.T) {
	useStorageDir(t)
	t.Run("one source", func(t *testing.T) {
		f := ingesttest.NewFileFake(ingesttest.Feeds("a", "b"))
		withSources(t, f)
		if code, _, stderr := runCLI(t, "ingest", ingesttest.FileName); code != 0 {
			t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
		}
		if f.Applied() != 1 || f.LoadsBeforeApply() != 0 {
			t.Errorf("applied %d times, %d loads before it; want once, before any load", f.Applied(), f.LoadsBeforeApply())
		}
	})
	t.Run("all", func(t *testing.T) {
		s := ingesttest.NewNamedFileFake("cpe", ingesttest.Feeds("a"))
		u := ingesttest.NewNamedFileFake("oval", ingesttest.Feeds("a"))
		withSources(t, s, u)
		if code, _, stderr := runCLI(t, "ingest", "all"); code != 0 {
			t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
		}
		for _, f := range []*ingesttest.FileFake{s, u} {
			if f.Applied() != 1 || f.LoadsBeforeApply() != 0 {
				t.Errorf("%s: applied %d times, %d loads before it; want once, before any load", f.Name(), f.Applied(), f.LoadsBeforeApply())
			}
		}
	})
}

// fakeProxy carries credentials the test checks never leak.
const fakeProxy = "http://user:secret@proxy.internal:3128" //nolint:gosec // G101: a fake credential

// Spec ingest-runs, "Upstream library settings are set by ingest only":
// scenario "Settings in place before the first item"; the proxy is logged
// without its credentials.
func TestIngestSetsUpstreamSettings(t *testing.T) {
	useStorageDir(t)
	t.Setenv("VULNFEED_INGEST_HTTP_PROXY", fakeProxy)
	withSources(t, ingesttest.NewFileFake(ingesttest.Feeds("a")))
	code, _, stderr := runCLI(t, "ingest", ingesttest.FileName)
	if code != 0 {
		t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
	}
	got := ingest.UpstreamSettings()
	if got["batch-size"] != 25 || got["log-json"] != true || got["http-proxy"] != "" {
		t.Errorf("upstream settings = %v", got)
	}
	// The proxy is on the default transport instead (harden-ingest-fetch
	// design D2, O1 b).
	tr, ok := http.DefaultTransport.(*http.Transport)
	if !ok || tr.Proxy == nil {
		t.Fatalf("http.DefaultTransport is %T with no Proxy", http.DefaultTransport)
	}
	// The default HTTP transport is set by ingest only, with the fetch
	// limits (spec ingest-runs; harden-ingest-fetch design D1).
	if http.DefaultTransport == goTransport || tr.ResponseHeaderTimeout != 60*time.Second {
		t.Errorf("http.DefaultTransport is Go's own or has no header limit (%v)", tr.ResponseHeaderTimeout)
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://ghcr.io/v2/", nil)
	if err != nil {
		t.Fatal(err)
	}
	if u, err := tr.Proxy(req); err != nil || u == nil || u.String() != fakeProxy {
		t.Errorf("transport proxy = %v, %v; want the configured proxy", u, err)
	}
	if !strings.Contains(stderr, "upstream settings") || !strings.Contains(stderr, "proxy.internal:3128") {
		t.Errorf("no log line with the upstream settings:\n%s", stderr)
	}
	if strings.Contains(stderr, "secret") {
		t.Errorf("stderr leaks the proxy credentials:\n%s", stderr)
	}
}

// Spec ingest-runs, "A source with no configured item has nothing to
// ingest": scenario "Source with no configured item" (CR-001). The real
// oval source with every release list empty loads nothing and exits 0.
func TestIngestOvalNoReleaseIsNothing(t *testing.T) {
	useStorageDir(t)
	code, _, stderr := runCLI(t, "--config", noOvalReleases(t), "ingest", "oval")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr:\n%s", code, stderr)
	}
	var found bool
	for line := range strings.SplitSeq(stderr, "\n") {
		if strings.Contains(line, `"msg":"nothing to ingest"`) && strings.Contains(line, `"source":"oval"`) &&
			strings.Contains(line, `"level":"INFO"`) {
			found = true
		}
	}
	if !found {
		t.Errorf("no INFO line with source oval saying nothing to ingest:\n%s", stderr)
	}
}

// Spec ingest-runs, "A panic while loading is an item failure": scenario
// "An item panics" (CR-004). The panic no longer ends the process with
// Go's exit status 2: a loads, b is flagged, and the run exits 3.
func TestIngestPanicExit3(t *testing.T) {
	useStorageDir(t)
	f := ingesttest.NewFileFake(ingesttest.Feeds("a", "b"))
	f.Panic("b", "nil map write")
	withSources(t, f)
	if code, _, stderr := runCLI(t, "ingest", ingesttest.FileName); code != 3 || !strings.Contains(stderr, "load panicked") {
		t.Fatalf("exit code = %d, want 3 with the panic logged; stderr:\n%s", code, stderr)
	}
}

// blockSource makes storage.dir unusable for source alone: the path of its
// lock directory is a regular file, so its run stops before any item loads.
func blockSource(t *testing.T, dir, source string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, source), nil, 0o600); err != nil {
		t.Fatal(err)
	}
}

// stoppedLine reports whether stderr has the ERROR line that names source
// as stopped (spec ingest-runs, "A stopped source counts against the exit
// code").
func stoppedLine(stderr, source string) bool {
	for line := range strings.SplitSeq(stderr, "\n") {
		if strings.Contains(line, `"level":"ERROR"`) && strings.Contains(line, "source run stopped") &&
			strings.Contains(line, `"source":"`+source+`"`) && strings.Contains(line, `"error":`) {
			return true
		}
	}
	return false
}

// Spec ingest-runs, "Ingest all": scenario "A source whose run stops does
// not stop the others" (CR-005). cpe cannot take its lock in storage.dir,
// so its run stops; oval still runs, and the run exits 3.
func TestIngestAllSourceStopsOthersRun(t *testing.T) {
	blockSource(t, useStorageDir(t), "cpe")
	s := ingesttest.NewNamedFileFake("cpe", ingesttest.Feeds("a", "b"))
	u := ingesttest.NewNamedFileFake("oval", ingesttest.Feeds("a"))
	withSources(t, s, u)
	code, _, stderr := runCLI(t, "ingest", "all")
	if code != 3 {
		t.Fatalf("exit code = %d, want 3 (cpe stopped, oval loaded); stderr:\n%s", code, stderr)
	}
	if !stoppedLine(stderr, "cpe") {
		t.Errorf("no ERROR line naming cpe as stopped:\n%s", stderr)
	}
	if len(s.Loaded()) != 0 || !slices.Equal(u.Loaded(), []string{"a"}) {
		t.Errorf("loaded: cpe %v, oval %v; want cpe nothing and oval [a]", s.Loaded(), u.Loaded())
	}
}

// Spec ingest-runs, "A stopped source counts against the exit code":
// scenario "Only a stopped source". The source's run stops before any item
// loads, so the run exits 1.
func TestIngestStoppedSourceExit1(t *testing.T) {
	blockSource(t, useStorageDir(t), ingesttest.FileName)
	s := ingesttest.NewFileFake(ingesttest.Feeds("a", "b"))
	withSources(t, s)
	code, _, stderr := runCLI(t, "ingest", ingesttest.FileName)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stderr:\n%s", code, stderr)
	}
	if !stoppedLine(stderr, ingesttest.FileName) {
		t.Errorf("no ERROR line naming %s as stopped:\n%s", ingesttest.FileName, stderr)
	}
	if len(s.Loaded()) != 0 {
		t.Errorf("%s loaded %v, want nothing", ingesttest.FileName, s.Loaded())
	}
}

// owned-sqlite-storage phase 4: with no database settings at all, `ingest
// all` runs every real source module, here through fixture steps and a
// fake windows-vuln-feed, publishes each under storage.dir and exits 0, and
// nothing it logs mentions a database.
func TestIngestNeedsNoDatabase(t *testing.T) {
	dir := useStorageDir(t)
	enableCveFeeds(t, "paloalto")
	t.Setenv("VULNFEED_SOURCES_CPE_NVD", "false")
	up := msrctest.New(t)
	up.Publish(t, "main", msrcShaA, msrcVulns, msrcSup)
	saved := newSources
	newSources = func(cfg config.Config) []ingest.Source {
		return []ingest.Source{
			cve.NewSource(cfg.Sources.CVE, cve.WithFetchSteps(map[string]cve.FetchStep{
				"paloalto": cveStep(paloaltoAdv("CVE-2024-0002")),
			})),
			cpe.NewSource(cfg.Sources.CPE, cpe.WithFetchSteps(map[string]cpe.FetchStep{
				"vuls": cpeStep(cpeVulsFixture...),
			})),
			oval.NewSource(config.OVALSource{Alpine: cfg.Sources.OVAL.Alpine},
				oval.WithFetchSteps(map[string]oval.FetchStep{"alpine": alpineStep(t)})),
			msrc.NewSource(cfg.Sources.MSRC, cfg.Ingest.HTTPProxy, msrc.WithBaseURLs(up.URL, up.URL)),
		}
	}
	t.Cleanup(func() { newSources = saved })

	code, _, stderr := runCLI(t, "ingest", "all")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr:\n%s", code, stderr)
	}
	if strings.Contains(strings.ToLower(stderr), "database") {
		t.Errorf("stderr mentions a database:\n%s", stderr)
	}
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	code, items := listSources(t, cfg)
	if code != http.StatusOK {
		t.Fatalf("/v1/sources status = %d", code)
	}
	ok := map[string]int{}
	for _, it := range items {
		if it["enabled"] != true {
			continue
		}
		if it["status"] != "ok" {
			t.Errorf("enabled item %v, want ok", it)
		}
		ok[it["source"].(string)]++
	}
	// paloalto; vuls; alpine 3.24 and 3.23; the single msrc item.
	if want := map[string]int{"cve": 1, "cpe": 1, "oval": 2, "msrc": 1}; !maps.Equal(ok, want) {
		t.Errorf("ok items per source = %v, want %v", ok, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "status")); err != nil {
		t.Errorf("no status directory in storage.dir: %v", err)
	}
}
