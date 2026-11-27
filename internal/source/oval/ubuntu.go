package oval

// This file ports goval-dictionary v0.15.3 (tag commit 2f5e347e8c3a)
// models/ubuntu/ubuntu.go, Copyright the goval-dictionary authors, Apache
// License 2.0 (licence shipped with the binary). Owner decision O8; design D15.
//
// Canonical's current OVAL feeds (generator v2) write each package's status
// as "is affected and has been fixed" or "might be affected and may need
// fixing", which goval's walkCriterion does not recognise, so it builds no
// package for any Ubuntu definition. Changes from upstream, and only these:
//   - walkUbuntuCriterion maps "is affected and has been fixed" to a package
//     with its fixed version (as "was vulnerable but has been fixed"), and
//     "might be affected and may need fixing" to a notFixedYet package (as
//     "is affected and needs fixing"); every older phrase keeps its meaning;
//   - public_date is also parsed as RFC 3339;
//   - the no-details branch is dropped: ingest sets no-details false, and
//     forbidigo bans package-level viper here;
//   - parseUbuntuObjects skips an object whose comment names no package,
//     where upstream indexes a nil match and panics;
//   - walkUbuntuCriterion records a criterion whose phrase it does not
//     recognise in a tally instead of logging it, and ubuntuConvertToModel
//     returns the tally, so buildUbuntu logs one warning per file with the
//     count and up to three examples (guard-empty-loads D8; upstream warned
//     once per criterion, 947,580 times for jammy);
//   - names carry "ubuntu" so they do not clash in this package; errors use
//     fmt.Errorf with upstream's wording.
//
// goval's XML types (models/ubuntu) are used as they are.
// TestUbuntuPortMatchesUpstream fails when a goval bump changes any upstream
// declaration copied here.

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/vulsio/goval-dictionary/models"
	"github.com/vulsio/goval-dictionary/models/ubuntu"
	"github.com/vulsio/goval-dictionary/models/util"
)

// ubuntuTally counts the criteria whose phrase the converter does not
// recognise, with up to ubuntuMaxExamples distinct comments as examples.
type ubuntuTally struct {
	count    int
	examples []string
}

// ubuntuMaxExamples bounds the examples a warning carries.
const ubuntuMaxExamples = 3

func (t *ubuntuTally) add(comment string) {
	t.count++
	if len(t.examples) < ubuntuMaxExamples && !slices.Contains(t.examples, comment) {
		t.examples = append(t.examples, comment)
	}
}

// ubuntuConvertToModel is upstream's ConvertToModel, which also returns the
// tally of unrecognised criteria.
func ubuntuConvertToModel(root *ubuntu.Root) ([]models.Definition, ubuntuTally, error) {
	var tally ubuntuTally
	tests, err := parseUbuntuTests(*root)
	if err != nil {
		return nil, tally, fmt.Errorf("Failed to parse oval.Tests. err: %w", err) //nolint:staticcheck // ST1005: upstream's wording
	}
	return parseUbuntuDefinitions(root.Definitions.Definitions, tests, &tally), tally, nil
}

// ubuntuDpkgInfoTest is upstream's dpkgInfoTest.
type ubuntuDpkgInfoTest struct {
	Name         string
	FixedVersion string
}

var ubuntuPkgComment = regexp.MustCompile(`The '(.*)' package binar.+`)

func parseUbuntuObjects(ovalObjs ubuntu.Objects) map[string]string {
	objs := map[string]string{}
	for _, obj := range ovalObjs.Textfilecontent54Object {
		matched := ubuntuPkgComment.FindAllStringSubmatch(obj.Comment, 1)
		if len(matched) == 0 || len(matched[0]) != 2 {
			continue
		}
		objs[obj.ID] = matched[0][1]
	}
	return objs
}

func parseUbuntuStates(objStates ubuntu.States) map[string]ubuntu.Textfilecontent54State {
	states := map[string]ubuntu.Textfilecontent54State{}
	for _, state := range objStates.Textfilecontent54State {
		states[state.ID] = state
	}
	return states
}

func parseUbuntuTests(root ubuntu.Root) (map[string]ubuntuDpkgInfoTest, error) {
	objs := parseUbuntuObjects(root.Objects)
	states := parseUbuntuStates(root.States)
	tests := map[string]ubuntuDpkgInfoTest{}
	for _, test := range root.Tests.Textfilecontent54Test {
		t, err := followUbuntuTestRefs(test, objs, states)
		if err != nil {
			return nil, fmt.Errorf("Failed to follow test refs. err: %w", err) //nolint:staticcheck // ST1005: upstream's wording
		}
		tests[test.ID] = t
	}
	return tests, nil
}

func followUbuntuTestRefs(test ubuntu.Textfilecontent54Test, objects map[string]string, states map[string]ubuntu.Textfilecontent54State) (ubuntuDpkgInfoTest, error) {
	var t ubuntuDpkgInfoTest

	// Follow object ref
	if test.Object.ObjectRef == "" {
		return t, nil
	}

	pkgName, ok := objects[test.Object.ObjectRef]
	if !ok {
		return t, fmt.Errorf("Failed to find object ref. object ref: %s, test ref: %s, err: invalid tests data", test.Object.ObjectRef, test.ID) //nolint:staticcheck // ST1005: upstream's wording
	}
	t.Name = pkgName

	// Follow state ref
	if test.State.StateRef == "" {
		return t, nil
	}

	state, ok := states[test.State.StateRef]
	if !ok {
		return t, fmt.Errorf("Failed to find state ref. state ref: %s, test ref: %s, err: invalid tests data", test.State.StateRef, test.ID) //nolint:staticcheck // ST1005: upstream's wording
	}

	if state.Subexpression.Datatype == "debian_evr_string" && state.Subexpression.Operation == "less than" {
		t.FixedVersion = state.Subexpression.Text
	}

	return t, nil
}

// ubuntuDateLayouts are upstream's public_date layouts plus RFC 3339, which
// generator v2 writes ("2019-10-23T18:15:00Z").
var ubuntuDateLayouts = []string{"2006-01-02", "2006-01-02 15:04:05", "2006-01-02 15:04:05 +0000", "2006-01-02 15:04:05 MST", time.RFC3339}

func parseUbuntuDefinitions(ovalDefs []ubuntu.Definition, tests map[string]ubuntuDpkgInfoTest, tally *ubuntuTally) []models.Definition {
	defs := []models.Definition{}

	for _, d := range ovalDefs {
		if strings.Contains(d.Description, "** REJECT **") {
			continue
		}

		cves := []models.Cve{}
		rs := make([]models.Reference, 0, len(d.References))
		for _, r := range d.References {
			if r.Source == "CVE" {
				cves = append(cves, models.Cve{
					CveID: r.RefID,
					Href:  r.RefURL,
				})
			}

			rs = append(rs, models.Reference{
				Source: r.Source,
				RefID:  r.RefID,
				RefURL: r.RefURL,
			})
		}

		for _, r := range d.Advisory.Refs {
			rs = append(rs, models.Reference{
				Source: "Ref",
				RefURL: r.URL,
			})
		}

		for _, r := range d.Advisory.Bugs {
			rs = append(rs, models.Reference{
				Source: "Bug",
				RefURL: r.URL,
			})
		}

		date := util.ParsedOrDefaultTime(ubuntuDateLayouts, d.Advisory.PublicDate)

		def := models.Definition{
			DefinitionID: d.ID,
			Title:        d.Title,
			Description:  d.Description,
			Advisory: models.Advisory{
				Severity:        d.Advisory.Severity,
				Cves:            cves,
				Bugzillas:       []models.Bugzilla{},
				AffectedCPEList: []models.Cpe{},
				Issued:          date,
				Updated:         date,
			},
			Debian:        nil,
			AffectedPacks: collectUbuntuPacks(d.Criteria, tests, tally),
			References:    rs,
		}

		defs = append(defs, def)
	}

	return defs
}

func collectUbuntuPacks(cri ubuntu.Criteria, tests map[string]ubuntuDpkgInfoTest, tally *ubuntuTally) []models.Package {
	return walkUbuntuCriterion(cri, tests, tally)
}

func walkUbuntuCriterion(cri ubuntu.Criteria, tests map[string]ubuntuDpkgInfoTest, tally *ubuntuTally) []models.Package {
	pkgs := []models.Package{}
	for _, c := range cri.Criterions {
		t, ok := tests[c.TestRef]
		if !ok {
			continue
		}

		if strings.Contains(c.Comment, "is related to the CVE in some way and has been fixed") || // status: not vulnerable(= not affected)
			strings.Contains(c.Comment, "is affected and may need fixing") { // status: needs-triage
			continue
		}

		if strings.Contains(c.Comment, "is affected and needs fixing") || // status: needed
			strings.Contains(c.Comment, "is affected, but a decision has been made to defer addressing it") || // status: deferred
			strings.Contains(c.Comment, "is affected. An update containing the fix has been completed and is pending publication") || // status: pending
			strings.Contains(c.Comment, "while related to the CVE in some way, a decision has been made to ignore this issue") || // status: ignored
			strings.Contains(c.Comment, "might be affected and may need fixing") { // generator v2: every status but released (O8)
			pkgs = append(pkgs, models.Package{
				Name:        t.Name,
				NotFixedYet: true,
			})
		} else if strings.Contains(c.Comment, "was vulnerable but has been fixed") || // status: released
			strings.Contains(c.Comment, "was vulnerable and has been fixed") || // status: released, only this comment: "firefox package in $RELEASE_NAME was vulnerable and has been fixed, but no release version available for it."
			strings.Contains(c.Comment, "is affected and has been fixed") { // generator v2: released (O8)
			pkgs = append(pkgs, models.Package{
				Name:        t.Name,
				Version:     t.FixedVersion,
				NotFixedYet: false,
			})
		} else {
			tally.add(c.Comment)
		}
	}

	for _, c := range cri.Criterias {
		if ps := walkUbuntuCriterion(c, tests, tally); len(ps) > 0 {
			pkgs = append(pkgs, ps...)
		}
	}
	return pkgs
}
