package oval

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/vulsio/goval-dictionary/models"
)

func roots(rels ...string) []models.Root {
	out := make([]models.Root, len(rels))
	for i, r := range rels {
		out[i] = models.Root{OSVersion: r, Definitions: []models.Definition{{DefinitionID: r}}}
	}
	return out
}

// Design D6: the definitions a load holds for its release, counting a SUSE
// release's service packs.
func TestDefinitionsFor(t *testing.T) {
	sles, oracle := familyByName("suse-enterprise-server"), familyByName("oracle")
	for _, tc := range []struct {
		f    *family
		rel  string
		in   []models.Root
		want int
	}{
		{oracle, "9", roots("9"), 1},
		{oracle, "8.9", roots("9"), 0},
		{oracle, "8.9", nil, 0},
		{oracle, "9", roots("9.1"), 0}, // no service packs outside SUSE
		{sles, "15", roots("15", "15.1", "15.7"), 3},
		{sles, "15", roots("15.7"), 1}, // a file holding only service packs
		{sles, "15", roots("15.x", "150", "16.1"), 0},
		{sles, "15.6", roots("15", "15.6", "15.6.1"), 1},
	} {
		if got := definitionsFor(tc.f, tc.rel, tc.in); got != tc.want {
			t.Errorf("definitionsFor(%s, %s, %d roots) = %d, want %d", tc.f.name, tc.rel, len(tc.in), got, tc.want)
		}
	}
}

// packRoots is a root per release, each with one definition holding n[i]
// affected packages.
func packRoots(rels []string, n []int) []models.Root {
	out := make([]models.Root, len(rels))
	for i, r := range rels {
		out[i] = models.Root{OSVersion: r, Definitions: []models.Definition{{
			DefinitionID: r, AffectedPacks: make([]models.Package, n[i]),
		}}}
	}
	return out
}

// Design D7: the affected packages a load holds for its release, over the
// same roots definitionsFor selects.
func TestPackagesFor(t *testing.T) {
	sles, ubuntu := familyByName("suse-enterprise-server"), familyByName("ubuntu")
	for _, tc := range []struct {
		name string
		f    *family
		rel  string
		rels []string
		n    []int
		want int
	}{
		{"one root", ubuntu, "24.04", []string{"24.04"}, []int{3}, 3},
		{"definitions without packages", ubuntu, "24.04", []string{"24.04"}, []int{0}, 0},
		{"other releases are ignored", ubuntu, "24.04", []string{"22.04"}, []int{5}, 0},
		{"no roots", ubuntu, "24.04", nil, nil, 0},
		{"service packs are summed", sles, "15", []string{"15", "15.1", "15.7"}, []int{1, 2, 4}, 7},
		{"only service packs", sles, "15", []string{"15.7"}, []int{2}, 2},
		{"service packs of other releases", sles, "15", []string{"15.x", "150", "16.1"}, []int{1, 1, 1}, 0},
		{"no service packs outside SUSE", ubuntu, "24", []string{"24.04"}, []int{4}, 0},
	} {
		in := packRoots(tc.rels, tc.n)
		if got := packagesFor(tc.f, tc.rel, in); got != tc.want {
			t.Errorf("%s: packagesFor(%s, %s) = %d, want %d", tc.name, tc.f.name, tc.rel, got, tc.want)
		}
	}
}

// fix-oval-read-consistency design D4: a root holding one definition ID
// twice fails the load, naming the family, the release and the ID; the same
// ID in two roots, and no repeat at all, pass.
func TestUniqueDefinitionIDs(t *testing.T) {
	sles, debian := familyByName("suse-enterprise-server"), familyByName("debian")
	root := func(rel string, ids ...string) models.Root {
		r := models.Root{OSVersion: rel}
		for _, id := range ids {
			r.Definitions = append(r.Definitions, models.Definition{DefinitionID: id})
		}
		return r
	}

	err := uniqueDefinitionIDs(debian, "12", []models.Root{root("12", "oval:a", "oval:b", "oval:a")})
	if err == nil {
		t.Fatal("a repeat in one root passed")
	}
	for _, want := range []string{"debian", "12", "oval:a"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %s", err, want)
		}
	}

	err = uniqueDefinitionIDs(sles, "15", []models.Root{root("15", "oval:a"), root("15.6", "oval:a", "oval:b"), root("15.7", "oval:b", "oval:b")})
	if err == nil || !strings.Contains(err.Error(), "oval:b") || !strings.Contains(err.Error(), "15.7") {
		t.Errorf("a repeat in service pack 15.7: %v, want an error naming oval:b and 15.7", err)
	}

	if err := uniqueDefinitionIDs(sles, "15", []models.Root{root("15", "oval:a"), root("15.6", "oval:a")}); err != nil {
		t.Errorf("the same ID in two roots: %v, want nil", err)
	}
	if err := uniqueDefinitionIDs(debian, "12", []models.Root{root("12", "oval:a", "oval:b")}); err != nil {
		t.Errorf("no repeats: %v, want nil", err)
	}
	if err := uniqueDefinitionIDs(debian, "12", nil); err != nil {
		t.Errorf("no roots: %v, want nil", err)
	}
}

// fakeInserter records, at each InsertOval, whether every earlier root was
// already dropped and whether the current one is whole, and fails on the
// call numbered failAt (1-based; 0 never).
type fakeInserter struct {
	all     []models.Root
	failAt  int
	calls   []string
	stale   []string
	partial []string
}

func (f *fakeInserter) InsertOval(r *models.Root) error {
	f.calls = append(f.calls, r.OSVersion)
	n := len(f.calls)
	for i := range n - 1 {
		if !reflect.DeepEqual(f.all[i], models.Root{}) {
			f.stale = append(f.stale, fmt.Sprintf("root %d still held at call %d", i, n))
		}
	}
	if len(r.Definitions) != 1 || r.Definitions[0].DefinitionID != r.OSVersion {
		f.partial = append(f.partial, r.OSVersion)
	}
	if n == f.failAt {
		return errors.New("boom")
	}
	return nil
}

// bound-ingest-memory D3: insertRoots stores the roots in order and drops
// each once stored, so an inserted service pack can be collected while the
// next one inserts; a failure stops it and leaves the rest untouched.
func TestInsertRootsDropsStored(t *testing.T) {
	sles := familyByName("suse-enterprise-server")
	rels := []string{"15", "15.1", "15.2", "15.3", "15.4"}

	t.Run("all stored", func(t *testing.T) {
		rs := roots(rels...)
		f := &fakeInserter{all: rs}
		if err := insertRoots(f, sles, "15", rs); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(f.calls, rels) {
			t.Errorf("inserted %v, want %v in order", f.calls, rels)
		}
		if len(f.stale) > 0 || len(f.partial) > 0 {
			t.Errorf("stale %v, partial %v; want every earlier root dropped and each root whole", f.stale, f.partial)
		}
		for i, r := range rs {
			if !reflect.DeepEqual(r, models.Root{}) {
				t.Errorf("root %d (%s) still held after the inserts", i, rels[i])
			}
		}
	})

	t.Run("third root fails", func(t *testing.T) {
		rs := roots(rels...)
		f := &fakeInserter{all: rs, failAt: 3}
		err := insertRoots(f, sles, "15", rs)
		if err == nil {
			t.Fatal("a failed insert returned nil")
		}
		for _, want := range []string{"suse-enterprise-server", "release 15.2", "boom"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q does not name %s", err, want)
			}
		}
		if !slices.Equal(f.calls, rels[:3]) {
			t.Errorf("inserted %v, want %v", f.calls, rels[:3])
		}
		if len(f.stale) > 0 {
			t.Errorf("stale: %v", f.stale)
		}
		for i := 2; i < len(rs); i++ {
			if rs[i].OSVersion != rels[i] {
				t.Errorf("root %d = %+v, want %s untouched", i, rs[i], rels[i])
			}
		}
	})
}
