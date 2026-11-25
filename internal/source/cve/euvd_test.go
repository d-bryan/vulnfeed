package cve

import (
	"reflect"
	"testing"
	"time"

	"github.com/vulsio/go-cve-dictionary/models"
)

// fxEuvd sets every EUVD field the mapper reads.
var fxEuvd = models.Euvd{
	EuvdID:           "EUVD-2024-0001",
	EnisaUUID:        "6f3a2c1e-0000-4000-8000-000000000001",
	Description:      "A command injection in GlobalProtect.",
	DatePublished:    fxPublished,
	DateUpdated:      fxModified,
	BaseScore:        10,
	BaseScoreVersion: "4.0",
	BaseScoreVector:  "CVSS:4.0/AV:N/AC:L/AT:N/PR:N/UI:N/VC:H/VI:H/VA:H/SC:N/SI:N/SA:N",
	References:       []models.EuvdReference{{Reference: fxReference}},
	Aliases:          []models.EuvdAlias{{Alias: "CVE-2024-3400"}, {Alias: "GHSA-0000-0000-0000"}},
	Assigner:         "palo_alto",
	EPSS:             94.3,
	ExploitedSince:   ptr(time.Date(2024, 4, 12, 0, 0, 0, 0, time.UTC)),
}

func init() {
	coverageRoots = append(coverageRoots, coverageRoot{
		slice: "Euvds",
		typ:   reflect.TypeFor[models.Euvd](),
		mapped: concat(
			[]string{
				"EuvdID", "EnisaUUID", "Description", "DatePublished", "DateUpdated",
				"BaseScore", "BaseScoreVersion", "BaseScoreVector", "Aliases.Alias",
				"Assigner", "EPSS", "ExploitedSince",
			},
			under("References.Reference", referencePaths),
		),
		fixtures: []any{fxEuvd},
	})
}

// TEST-008: the EUVD mapping as golden JSON.
func TestGoldenEuvd(t *testing.T) {
	golden(t, "euvd", mapEuvd(fxEuvd))
}
