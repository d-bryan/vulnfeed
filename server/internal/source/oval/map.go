package oval

import (
	"time"

	"github.com/vulsio/goval-dictionary/models"
)

// placeholderDate is the date goval's converters write when a feed gives
// none (models.go, util.ParsedOrDefaultTime and the converters at v0.15.3).
var placeholderDate = time.Date(1000, time.January, 1, 0, 0, 0, 0, time.UTC)

// mapDefinition maps goval's definition to our DTO, field for field (design
// D10). Every list is present, empty when goval stores none.
func mapDefinition(d *models.Definition) OvalDefinition {
	out := OvalDefinition{
		DefinitionID:     d.DefinitionID,
		Title:            d.Title,
		Description:      d.Description,
		Advisory:         mapAdvisory(&d.Advisory),
		AffectedPackages: mapAll(d.AffectedPacks, mapPackage),
		References:       mapAll(d.References, mapReference),
	}
	if d.Debian != nil {
		out.Debian = &OvalDebian{Dsa: d.Debian.DSA, MoreInfo: d.Debian.MoreInfo, Date: dateOrNil(d.Debian.Date)}
	}
	return out
}

func mapAdvisory(a *models.Advisory) OvalAdvisory {
	return OvalAdvisory{
		Severity:            a.Severity,
		Cves:                mapAll(a.Cves, mapCve),
		Bugzillas:           mapAll(a.Bugzillas, mapBugzilla),
		AffectedResolutions: mapAll(a.AffectedResolution, mapResolution),
		AffectedCpes:        mapAll(a.AffectedCPEList, func(c models.Cpe) string { return c.Cpe }),
		AffectedRepository:  a.AffectedRepository,
		Issued:              dateOrNil(a.Issued),
		Updated:             dateOrNil(a.Updated),
	}
}

func mapCve(c models.Cve) OvalCve {
	return OvalCve{CveID: c.CveID, Cvss2: c.Cvss2, Cvss3: c.Cvss3, Cwe: c.Cwe, Impact: c.Impact, Href: c.Href, Public: c.Public}
}

func mapBugzilla(b models.Bugzilla) OvalBugzilla {
	return OvalBugzilla{BugzillaID: b.BugzillaID, URL: b.URL, Title: b.Title}
}

func mapResolution(r models.Resolution) OvalResolution {
	return OvalResolution{State: r.State, Components: mapAll(r.Components, func(c models.Component) string { return c.Component })}
}

func mapPackage(p models.Package) OvalPackage {
	return OvalPackage{Name: p.Name, Version: p.Version, Arch: p.Arch, NotFixedYet: p.NotFixedYet, ModularityLabel: p.ModularityLabel}
}

func mapReference(r models.Reference) OvalReference {
	return OvalReference{Source: r.Source, RefID: r.RefID, RefURL: r.RefURL}
}

// mapAll maps every element of in with f, giving an empty (never nil)
// slice, so each list is an array in JSON.
func mapAll[T, U any](in []T, f func(T) U) []U {
	out := make([]U, len(in))
	for i, v := range in {
		out[i] = f(v)
	}
	return out
}

// dateOrNil omits an unknown date: goval's zero time or its 1000-01-01
// placeholder (design D10). Others are reported in UTC.
func dateOrNil(t time.Time) *time.Time {
	if t.IsZero() || t.Equal(placeholderDate) {
		return nil
	}
	u := t.UTC()
	return &u
}
