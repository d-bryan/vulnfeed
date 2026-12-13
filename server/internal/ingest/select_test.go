package ingest

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/d-bryan/vulnfeed/server/internal/store"
)

// stubSource is a FileSource with fixed items and no loading.
type stubSource struct {
	name  string
	items []Item
}

func (s stubSource) Name() string              { return s.name }
func (s stubSource) Items() []Item             { return s.items }
func (s stubSource) StaleAfter() time.Duration { return 0 }
func (s stubSource) UpstreamVersion() string   { return "test" }
func (s stubSource) ApplyUpstreamSettings()    {}
func (s stubSource) StoreItem(it Item) string  { return it.String() }
func (s stubSource) SchemaVersion() int        { return 1 }
func (s stubSource) LoadFile(context.Context, *store.Build, Item) (store.Meta, error) {
	return store.Meta{}, nil
}

var feeds = stubSource{name: "s", items: []Item{
	{Feed: "a", Enabled: true, Switch: "sources.s.a"},
	{Feed: "b", Enabled: true, Switch: "sources.s.b"},
	{Feed: "c", Enabled: false, Switch: "sources.s.c"},
}}

var releases = stubSource{name: "r", items: []Item{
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
	empty := stubSource{name: "oval"}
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

// Design D8: "all" is reserved, and source names are checked once when the
// sources are wired.
func TestSourceNameAllReserved(t *testing.T) {
	for _, tc := range []struct {
		name string
		srcs []Source
	}{
		{"all", []Source{stubSource{name: All}}},
		{"empty name", []Source{stubSource{name: ""}}},
		{"duplicate", []Source{feeds, feeds}},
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

// owned-sqlite-storage phase 4: every source keeps its data in storage.dir,
// so a source that is not a FileSource is refused, naming it.
func TestCheckSourcesFileOnly(t *testing.T) {
	err := CheckSources([]Source{feeds, kindless{stubSource{name: "x"}}})
	if err == nil || !strings.Contains(err.Error(), `"x"`) || !strings.Contains(err.Error(), "file source") {
		t.Fatalf("CheckSources = %v, want an error naming source \"x\" as not a file source", err)
	}
}

// kindless is a Source that is not a FileSource, so Run would not know
// where its data goes.
type kindless struct{ s stubSource }

func (k kindless) Name() string              { return k.s.Name() }
func (k kindless) Items() []Item             { return k.s.Items() }
func (k kindless) StaleAfter() time.Duration { return 0 }
func (k kindless) UpstreamVersion() string   { return "test" }
func (k kindless) ApplyUpstreamSettings()    {}
