package main

import (
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/server/internal/config"
	"github.com/d-bryan/vulnfeed/server/internal/source/cpe"
	"github.com/d-bryan/vulnfeed/server/internal/source/cve"
	"github.com/d-bryan/vulnfeed/server/internal/source/msrc"
	"github.com/d-bryan/vulnfeed/server/internal/source/oval"
	"github.com/d-bryan/vulnfeed/server/internal/status"
)

// settings has the switches of sdk/test/fixtures/vulnfeed-config.yaml, which
// the later integration suites start the server with. The generator is given
// the same file, so the items it loads are the items the server lists.
const settings = `
stale_after: 87600h
sources:
  cve:
    nvd: true
    vulncheck: false
    euvd: false
    cisco: false
    paloalto: true
    mitre: false
    fortinet: false
    jvn: false
  cpe:
    nvd: true
    vuls: false
    jvn: false
  oval:
    debian: ["12"]
    ubuntu: []
    alpine: []
    redhat: []
    oracle: []
    amazon: []
    fedora: []
    suse:
      suse-enterprise-server: []
      opensuse-leap: []
  msrc:
    enabled: true
    ref: %s
`

// writeConfig writes the settings file with msrc.ref set to ref.
func writeConfig(t *testing.T, ref string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "vulnfeed-config.yaml")
	body := strings.Replace(settings, "%s", ref, 1)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// generate runs the generator into a new directory and returns it.
func generate(t *testing.T) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "data")
	if err := run(t.Context(), writeConfig(t, "main"), out, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatalf("run: %v", err)
	}
	return out
}

// layout lists what a dataset holds that two datasets must share: each item
// directory (<source>/<item>) and each status file, relative to dir.
func layout(t *testing.T, dir string) []string {
	t.Helper()
	var got []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		depth := strings.Count(rel, string(filepath.Separator)) + 1
		switch {
		case rel == ".":
		case d.IsDir() && depth == 2 && !strings.HasPrefix(rel, "status"+string(filepath.Separator)):
			got = append(got, rel)
		case !d.IsDir() && strings.HasPrefix(rel, "status"+string(filepath.Separator)):
			got = append(got, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	return got
}

func TestDatasetLoadsEveryEnabledItem(t *testing.T) {
	out := generate(t)

	recs, err := status.Files{Dir: filepath.Join(out, "full", "status")}.List()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range recs {
		k := status.Key{Source: r.Source, Feed: r.Feed, Release: r.Release}
		got = append(got, k.String())
		if r.LastSuccessAt.IsZero() {
			t.Errorf("%s: no success recorded", k)
		}
		if r.LastError != "" {
			t.Errorf("%s: error %q", k, r.LastError)
		}
	}
	want := []string{"cpe/nvd", "cve/nvd", "cve/paloalto", "msrc", "oval/debian/12"}
	if !slices.Equal(got, want) {
		t.Errorf("full status records = %q, want %q", got, want)
	}

	t.Run("partial holds the same items without oval", func(t *testing.T) {
		full := layout(t, filepath.Join(out, "full"))
		wantPartial := slices.DeleteFunc(slices.Clone(full), func(p string) bool {
			return strings.HasPrefix(p, "oval"+string(filepath.Separator)) || p == filepath.Join("status", "oval.json")
		})
		gotPartial := layout(t, filepath.Join(out, "partial"))
		if !slices.Equal(gotPartial, wantPartial) {
			t.Errorf("partial layout = %q, want %q", gotPartial, wantPartial)
		}
		if len(wantPartial) == len(full) {
			t.Errorf("full layout %q has no oval entry to leave out", full)
		}
		if _, err := os.Stat(filepath.Join(out, "partial", "oval")); !os.IsNotExist(err) {
			t.Errorf("partial has an oval directory: stat error %v", err)
		}
	})
}

func TestDatasetIsReadableByOtherUsers(t *testing.T) {
	// A restrictive umask is what a CI runner or a hardened shell may have;
	// the dataset must not depend on it.
	oldUmask := setUmask(0o077)
	t.Cleanup(func() { setUmask(oldUmask) })
	out := generate(t)

	var seen int
	err := filepath.WalkDir(out, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		seen++
		mode := info.Mode().Perm()
		switch {
		case d.IsDir() && mode&0o005 != 0o005:
			t.Errorf("directory %s has mode %o, others cannot read and enter it", path, mode)
		case !d.IsDir() && mode&0o004 == 0:
			t.Errorf("file %s has mode %o, others cannot read it", path, mode)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen < 10 {
		t.Errorf("walked %d entries, want a whole dataset", seen)
	}
}

func TestDatasetRefusesAnExistingDirectory(t *testing.T) {
	for _, existing := range []string{"full", "partial"} {
		t.Run(existing, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "data")
			marker := filepath.Join(out, existing, "keep.txt")
			if err := os.MkdirAll(filepath.Dir(marker), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(marker, []byte("mine"), 0o600); err != nil {
				t.Fatal(err)
			}

			err := run(t.Context(), writeConfig(t, "main"), out, slog.New(slog.DiscardHandler))
			if err == nil || !strings.Contains(err.Error(), filepath.Join(out, existing)) {
				t.Fatalf("run error = %v, want one naming %s", err, filepath.Join(out, existing))
			}
			entries, rerr := os.ReadDir(out)
			if rerr != nil {
				t.Fatal(rerr)
			}
			if len(entries) != 1 || entries[0].Name() != existing {
				t.Errorf("out holds %v, want only %s", entries, existing)
			}
			if b, rerr := os.ReadFile(marker); rerr != nil || string(b) != "mine" { //nolint:gosec // G304: a path this test made
				t.Errorf("existing file = %q, %v; want it unchanged", b, rerr)
			}
		})
	}
}

func TestDatasetReportsAFailedItem(t *testing.T) {
	out := filepath.Join(t.TempDir(), "data")
	err := run(t.Context(), writeConfig(t, "no-such-ref"), out, slog.New(slog.DiscardHandler))
	if err == nil || !strings.Contains(err.Error(), "msrc") {
		t.Fatalf("run error = %v, want one naming msrc", err)
	}
	// Nothing half-written is left to be taken for a dataset.
	for _, d := range []string{"full", "partial"} {
		if _, serr := os.Stat(filepath.Join(out, d)); !os.IsNotExist(serr) {
			t.Errorf("%s was left behind: stat error %v", d, serr)
		}
	}
}

// TestDatasetAnswersTheScenarioQueries reads the dataset back through the
// modules' stores with the queries the integration suites make, so a record
// that the load accepts but a query cannot reach fails here.
func TestDatasetAnswersTheScenarioQueries(t *testing.T) {
	out := generate(t)
	cfg, err := config.Load(writeConfig(t, "main"))
	if err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.DiscardHandler)
	full := filepath.Join(out, "full")

	t.Run("every CVE matches the versionless CPE", func(t *testing.T) {
		s := cve.NewStore(full, cfg.Sources.CVE, logger)
		defer s.Close()
		got, err := s.ListIDs(t.Context(), "cpe:/a:examplecorp:widget_server")
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"CVE-2099-1001", "CVE-2099-1002", "CVE-2099-1003", "CVE-2099-1004"}
		if !slices.Equal(got, want) {
			t.Errorf("CVE IDs = %q, want %q", got, want)
		}
	})

	t.Run("CVE-2099-1001 is in both feeds", func(t *testing.T) {
		s := cve.NewStore(full, cfg.Sources.CVE, logger)
		defer s.Close()
		d, found, err := s.Get(t.Context(), "CVE-2099-1001")
		if err != nil || !found {
			t.Fatalf("Get = found %v, error %v", found, err)
		}
		if len(d.Nvd) != 1 || len(d.Paloalto) != 1 || d.Paloalto[0].AdvisoryID != "EXAMPLE-SA-2099-0001" {
			t.Errorf("detail holds %d nvd and %d paloalto records, want one of each with advisory EXAMPLE-SA-2099-0001", len(d.Nvd), len(d.Paloalto))
		}
		other, found, err := s.Get(t.Context(), "CVE-2099-1002")
		if err != nil || !found || len(other.Nvd) != 1 || len(other.Paloalto) != 0 {
			t.Errorf("CVE-2099-1002 = %d nvd, %d paloalto, found %v, error %v; want nvd only", len(other.Nvd), len(other.Paloalto), found, err)
		}
	})

	t.Run("the full title ranks the known CPE first", func(t *testing.T) {
		s := cpe.NewStore(full, cfg.Sources.CPE, logger)
		defer s.Close()
		got, err := s.Search(t.Context(), "Example Corp Widget Server 1.0", 10)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) < 3 {
			t.Fatalf("search returned %d matches, want the known CPE and both decoys", len(got))
		}
		if got[0].URI != "cpe:/a:examplecorp:widget_server:1.0" {
			t.Errorf("first match = %q, want cpe:/a:examplecorp:widget_server:1.0", got[0].URI)
		}
	})

	t.Run("oval lists three definitions of widget-utils", func(t *testing.T) {
		s := oval.NewStore(full, cfg.Sources.OVAL, logger)
		defer s.Close()
		page, err := s.PackagePage(t.Context(), "debian", "12", "widget-utils", "", "", 2)
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for {
			for _, d := range page.Items {
				ids = append(ids, d.DefinitionID)
			}
			if page.NextCursor == "" {
				break
			}
			if page, err = s.PackagePage(t.Context(), "debian", "12", "widget-utils", "", page.NextCursor, 2); err != nil {
				t.Fatal(err)
			}
		}
		want := []string{"oval:org.debian:def:9001", "oval:org.debian:def:9002", "oval:org.debian:def:9003"}
		if !slices.Equal(ids, want) {
			t.Errorf("definition IDs = %q, want %q", ids, want)
		}
	})

	t.Run("msrc answers the CVE and the KB chain", func(t *testing.T) {
		s := msrc.NewStore(full, cfg.Sources.MSRC, logger)
		defer s.Close()
		v, found, err := s.Vulnerability(t.Context(), "CVE-2099-2001")
		if err != nil || !found {
			t.Fatalf("Vulnerability = found %v, error %v", found, err)
		}
		var articles []string
		for _, p := range v.Products {
			if p.Name == "Example OS 1 for x64-based Systems" {
				for _, kb := range p.Kbs {
					articles = append(articles, kb.Article)
				}
			}
		}
		if !slices.Contains(articles, "9000001") {
			t.Errorf("product kbs = %q, want article 9000001", articles)
		}

		sup, found, err := s.Supersedence(t.Context(), "9000001")
		if err != nil || !found || !slices.Equal(sup.SupersededBy.KbIDs, []string{"9000002", "9000003"}) {
			t.Errorf("supersedence of 9000001 = %v, found %v, error %v; want 9000002 and 9000003", sup.SupersededBy.KbIDs, found, err)
		}
		if _, found, err := s.Supersedence(t.Context(), "9000003"); err != nil || found {
			t.Errorf("supersedence of 9000003: found %v, error %v; want not found", found, err)
		}
	})

	t.Run("partial has no oval data", func(t *testing.T) {
		s := oval.NewStore(filepath.Join(out, "partial"), cfg.Sources.OVAL, logger)
		defer s.Close()
		page, err := s.PackagePage(t.Context(), "debian", "12", "widget-utils", "", "", 10)
		if err != nil || len(page.Items) != 0 || page.NextCursor != "" {
			t.Errorf("partial page = %d items, cursor %q, error %v; want an empty page", len(page.Items), page.NextCursor, err)
		}
	})
}
