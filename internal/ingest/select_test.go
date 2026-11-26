package ingest

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// stubSource is a Source with fixed items and no loading.
type stubSource struct {
	name, schema string
	items        []Item
}

func (s stubSource) Name() string                             { return s.name }
func (s stubSource) Schema() string                           { return s.schema }
func (s stubSource) Items() []Item                            { return s.items }
func (s stubSource) StaleAfter() time.Duration                { return 0 }
func (s stubSource) UpstreamVersion() string                  { return "test" }
func (s stubSource) ApplyUpstreamSettings()                   {}
func (s stubSource) Load(context.Context, string, Item) error { return nil }

var feeds = stubSource{name: "s", schema: "cve", items: []Item{
	{Feed: "a", Enabled: true, Switch: "sources.s.a"},
	{Feed: "b", Enabled: true, Switch: "sources.s.b"},
	{Feed: "c", Enabled: false, Switch: "sources.s.c"},
}}

var releases = stubSource{name: "r", schema: "oval", items: []Item{
	{Family: "debian", Release: "13", Enabled: true, Switch: "sources.r.debian"},
	{Family: "debian", Release: "12", Enabled: true, Switch: "sources.r.debian"},
	{Family: "ubuntu", Release: "24.04", Enabled: false, Switch: "sources.r.ubuntu"},
}}

func labels(items []Item) string {
	var out []string
	for _, it := range items {
		out = append(out, it.String())
	}
	return strings.Join(out, " ")
}

// Spec ingest-runs, "A run loads a source item by item": no flags select
// every enabled item, in order, and never a disabled one.
func TestSelectAll(t *testing.T) {
	got, err := Select(feeds, Selection{})
	if err != nil || labels(got) != "a b" {
		t.Fatalf("Select = %q, %v; want \"a b\"", labels(got), err)
	}
}

// Spec service-cli, "Ingest selection flags": selected feed only.
func TestSelectFeed(t *testing.T) {
	got, err := Select(feeds, Selection{Feed: "b"})
	if err != nil || labels(got) != "b" {
		t.Fatalf("Select = %q, %v; want \"b\"", labels(got), err)
	}
	got, err = Select(releases, Selection{Family: "debian", Release: "12"})
	if err != nil || labels(got) != "debian/12" {
		t.Fatalf("Select = %q, %v; want \"debian/12\"", labels(got), err)
	}
}

// Spec service-cli: a flag the source does not use is a usage error.
func TestSelectUnusedFlag(t *testing.T) {
	_, err := Select(feeds, Selection{Family: "debian"})
	var se *SelectionError
	if !errors.As(err, &se) || !strings.Contains(err.Error(), "--family") {
		t.Fatalf("err = %v, want a SelectionError naming --family", err)
	}
}

// Spec service-cli, scenario "Unknown feed": the error names the value and
// lists the valid ones.
func TestSelectUnknownValue(t *testing.T) {
	_, err := Select(feeds, Selection{Feed: "z"})
	var se *SelectionError
	if !errors.As(err, &se) {
		t.Fatalf("err = %v, want a SelectionError", err)
	}
	for _, want := range []string{`"z"`, "a, b, c"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %s", err, want)
		}
	}
}

// Spec service-cli, scenario "Disabled item selected": names the switch.
func TestSelectDisabledOnly(t *testing.T) {
	_, err := Select(feeds, Selection{Feed: "c"})
	var se *SelectionError
	if !errors.As(err, &se) || !strings.Contains(err.Error(), "disabled") || !strings.Contains(err.Error(), "sources.s.c") {
		t.Fatalf("err = %v, want a SelectionError naming sources.s.c as disabled", err)
	}
}

// Spec ingest-runs, "A source with no configured item has nothing to
// ingest": with no flag a source without items selects nothing and is no
// error; a flag stays a usage error that says the source has no item
// (harden-ingest-runs design D1).
func TestSelectNoItems(t *testing.T) {
	empty := stubSource{name: "oval", schema: "oval"}
	got, err := Select(empty, Selection{})
	if err != nil || len(got) != 0 {
		t.Fatalf("Select = %q, %v; want nothing and no error", labels(got), err)
	}
	_, err = Select(empty, Selection{Family: "debian"})
	var se *SelectionError
	if !errors.As(err, &se) || !strings.Contains(err.Error(), "has no configured item") {
		t.Fatalf("err = %v, want a SelectionError saying source oval has no configured item", err)
	}
}

// Design D8: "all" is reserved, and source names and schemas are checked
// once when the sources are wired.
func TestSourceNameAllReserved(t *testing.T) {
	for _, tc := range []struct {
		name string
		srcs []Source
	}{
		{"all", []Source{stubSource{name: All, schema: "cve"}}},
		{"empty name", []Source{stubSource{name: "", schema: "cve"}}},
		{"duplicate", []Source{feeds, feeds}},
		{"unknown schema", []Source{stubSource{name: "x", schema: "public"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := CheckSources(tc.srcs); err == nil {
				t.Errorf("CheckSources accepted %s", tc.name)
			}
		})
	}
	if err := CheckSources([]Source{feeds, releases}); err != nil {
		t.Errorf("CheckSources rejected valid sources: %v", err)
	}
}

// Design D7 (harden-ingest-runs): a source whose lock keys equal the keys
// db.Prepare reserves is rejected, so preparation never waits on a source's
// run.
func TestCheckSourcesReservedLockKey(t *testing.T) {
	saved := reservedLockKeys
	t.Cleanup(func() { reservedLockKeys = saved })
	reservedLockKeys = func() (int32, int32) { return LockKeys(feeds.name) }
	err := CheckSources([]Source{feeds})
	if err == nil || !strings.Contains(err.Error(), "lock key") {
		t.Errorf("CheckSources = %v, want an error naming the reserved lock key", err)
	}
}
