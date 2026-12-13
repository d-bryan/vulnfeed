package fixtures

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/cli"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/run"
)

// commitSHA is a full git commit SHA; any other sources.msrc.ref (a branch or a
// tag) pins nothing to compare with.
var commitSHA = regexp.MustCompile(`^[0-9a-f]{40}$`)

// meta is the meta row of one generation.
type meta struct {
	SchemaVersion    int    `json:"schema_version"`
	CodeVersion      string `json:"code_version"`
	UpstreamVersion  string `json:"upstream_version"`
	UpstreamRevision string `json:"upstream_revision"`
}

// readMeta reads a generation's meta row with the sqlite3 command, opening the
// file read-only and immutable so the export is never written.
func readMeta(r run.Runner, path string) (meta, error) {
	out, err := r.Run("sqlite3", []string{"-json", "file:" + path + "?mode=ro&immutable=1",
		"select schema_version, code_version, upstream_version, upstream_revision from meta"})
	if err != nil {
		return meta{}, fmt.Errorf("sqlite3 cannot read its meta row: %w", err)
	}
	var rows []meta
	if err := json.Unmarshal(out, &rows); err != nil || len(rows) != 1 {
		return meta{}, fmt.Errorf("meta row is not one JSON row: %s", tail(string(out), 200))
	}
	return rows[0], nil
}

// checkExport runs every check of "Export copies are checked first" before
// anything is copied, and returns the export's absolute path and the item
// records. from is resolved against the repository root.
func checkExport(r run.Runner, root, from string, cfg Config, say func(string, ...any)) (string, []itemRecord, error) {
	if !filepath.IsAbs(from) {
		from = filepath.Join(root, from)
	}
	from = filepath.Clean(from)
	if info, err := os.Stat(from); err != nil || !info.IsDir() {
		return "", nil, cli.Fail(sub, from, "is not a directory; FROM names a server export (make export in the server repository)")
	}
	if _, err := r.Run("sqlite3", []string{"-version"}); err != nil {
		return "", nil, cli.Fail(sub, "sqlite3", "is needed to read the export's meta rows and did not run: "+err.Error())
	}
	var problems []string
	var items []itemRecord
	for _, it := range cfg.Items {
		gen, err := current(from, it)
		if err != nil {
			problems = append(problems, it.Path()+": "+err.Error())
			continue
		}
		if !exists(filepath.Join(from, filepath.FromSlash(it.Path()), gen)) {
			problems = append(problems, fmt.Sprintf("%s: CURRENT names %s, which does not exist", it.Path(), gen))
			continue
		}
		items = append(items, itemRecord{Item: it.Path(), Generation: gen})
	}
	if len(problems) > 0 {
		return "", nil, cli.Fail(sub, from, "lacks enabled items, so nothing was copied: "+strings.Join(problems, "; "))
	}
	schemas := map[string]map[int][]string{}
	codes := map[string]bool{}
	for i, it := range items {
		m, err := readMeta(r, filepath.Join(from, filepath.FromSlash(it.Item), it.Generation))
		if err != nil {
			problems = append(problems, it.Item+": "+err.Error())
			continue
		}
		items[i].SchemaVersion, items[i].CodeVersion = m.SchemaVersion, m.CodeVersion
		items[i].UpstreamVersion, items[i].UpstreamRevision = m.UpstreamVersion, m.UpstreamRevision
		src := strings.SplitN(it.Item, "/", 2)[0]
		if schemas[src] == nil {
			schemas[src] = map[int][]string{}
		}
		schemas[src][m.SchemaVersion] = append(schemas[src][m.SchemaVersion], it.Item)
		codes[m.CodeVersion] = true
		if it.Item == "msrc/msrc" && commitSHA.MatchString(cfg.MSRCRef) && m.UpstreamRevision != cfg.MSRCRef {
			problems = append(problems, fmt.Sprintf("msrc/msrc holds MSRC data at %s, but sources.msrc.ref in %s pins %s; move the pin or export MSRC again at the pinned commit",
				m.UpstreamRevision, Settings, cfg.MSRCRef))
		}
	}
	for src, byVersion := range schemas {
		if len(byVersion) < 2 {
			continue
		}
		var parts []string
		for v, its := range byVersion {
			for _, it := range its {
				parts = append(parts, fmt.Sprintf("%s schema_version %d", it, v))
			}
		}
		sort.Strings(parts)
		problems = append(problems, fmt.Sprintf("the %s generations mix schema versions: %s", src, strings.Join(parts, ", ")))
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return "", nil, cli.Fail(sub, from, "cannot be copied: "+strings.Join(problems, "; "))
	}
	var list []string
	for c := range codes {
		list = append(list, c)
	}
	sort.Strings(list)
	// "(devel)" means a server built from a checkout, not a release: accepted and recorded (ADR-0022).
	say("copying from %s, built by server code versions %s", from, strings.Join(list, ", "))
	return from, items, nil
}

// fromExport copies the checked items and the enabled sources' status files
// into the work directory, then checks and keeps the snapshot.
func (b builder) fromExport(from string, items []itemRecord, serveRef string) error {
	sources := map[string]bool{}
	for _, it := range items {
		dir := filepath.FromSlash(it.Item)
		for _, name := range []string{"CURRENT", it.Generation} {
			if err := b.copyInto(from, filepath.Join(dir, name)); err != nil {
				return err
			}
		}
		sources[strings.SplitN(it.Item, "/", 2)[0]] = true
	}
	for src := range sources {
		rel := filepath.Join("status", src+".json")
		if !exists(filepath.Join(from, rel)) {
			continue // the serve check reports the source's items never-loaded
		}
		if err := b.copyInto(from, rel); err != nil {
			return err
		}
	}
	checked, err := b.checkSources(serveRef)
	if err != nil {
		return err
	}
	return b.keep(checked, record{BuiltBy: "export", From: from, Items: items})
}

func (b builder) copyInto(from, rel string) error {
	dst := filepath.Join(b.workFull(), rel)
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return cli.Fail(sub, work, err.Error())
	}
	if err := b.o.Copy(filepath.Join(from, rel), dst); err != nil {
		return cli.Fail(sub, filepath.ToSlash(rel), "cannot copy from the export: "+err.Error())
	}
	return nil
}
