// Package cvetest provides the invented CVE records of cmd/synthdata as
// fetch steps for cve.WithFetchSteps, so a load reads them instead of the
// network. Only tests and cmd/synthdata import it. Every record is made up:
// no feed's terms apply to it.
package cvetest

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/vulsio/go-cve-dictionary/models"

	"github.com/d-bryan/vulnfeed/server/internal/source/cve"
)

// The invented product every record names.
const (
	vendor  = "examplecorp"
	product = "widget_server"
)

// widgetCVE is the facts one invented CVE is built from.
type widgetCVE struct {
	id          string
	description string
	score       float64
	severity    string
	vector      string
	// version is the affected version; an empty one names a range ending
	// before 2.0 instead.
	version string
}

var widgetCVEs = []widgetCVE{
	{"CVE-2099-1001", "Example Corp Widget Server 1.0 lets a remote user run commands through its admin API.", 9.8, "CRITICAL", "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H", "1.0"},
	{"CVE-2099-1002", "Example Corp Widget Server 1.0 discloses files outside its web root.", 7.5, "HIGH", "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:N/A:N", "1.0"},
	{"CVE-2099-1003", "Example Corp Widget Server 1.5 stores session tokens in a world readable file.", 5.5, "MEDIUM", "CVSS:3.1/AV:L/AC:L/PR:L/UI:N/S:U/C:H/I:N/A:N", "1.5"},
	{"CVE-2099-1004", "Example Corp Widget Server before 2.0 crashes on a malformed request.", 3.7, "LOW", "CVSS:3.1/AV:N/AC:H/PR:N/UI:N/S:U/C:N/I:N/A:L", ""},
}

var (
	published = time.Date(2026, 1, 12, 9, 0, 0, 0, time.UTC)
	modified  = time.Date(2026, 1, 20, 16, 30, 0, 0, time.UTC)
)

// cpeBase is the invented product at version, or, for an empty version, with
// a range that ends before 2.0.
func cpeBase(version string) models.CpeBase {
	base := models.CpeBase{
		URI:             "cpe:/a:" + vendor + ":" + product,
		FormattedString: "cpe:2.3:a:" + vendor + ":" + product + ":*:*:*:*:*:*:*:*",
		WellFormedName:  `wfn:[part="a", vendor="` + vendor + `", product="` + product + `"]`,
		CpeWFN:          models.CpeWFN{Part: "a", Vendor: vendor, Product: product},
	}
	if version == "" {
		base.VersionEndExcluding = "2.0"
		return base
	}
	base.URI += ":" + version
	base.FormattedString = "cpe:2.3:a:" + vendor + ":" + product + ":" + version + ":*:*:*:*:*:*:*"
	base.WellFormedName = `wfn:[part="a", vendor="` + vendor + `", product="` + product + `", version="` + strings.ReplaceAll(version, ".", `\.`) + `"]`
	base.Version = version
	return base
}

func (c widgetCVE) cvss3() models.Cvss3 {
	return models.Cvss3{
		VectorString: c.vector, BaseScore: c.score, BaseSeverity: c.severity,
	}
}

// nvd is c as the NVD feed's record, with the bytes of its published file.
func (c widgetCVE) nvd() (models.Nvd, []byte) {
	rec := models.Nvd{
		CveID:        c.id,
		Descriptions: []models.NvdDescription{{Lang: "en", Value: c.description}},
		Cvss3:        []models.NvdCvss3{{Source: "nvd@example.com", Type: "Primary", Cvss3: c.cvss3()}},
		Cwes:         []models.NvdCwe{{Source: "nvd@example.com", Type: "Primary", CweID: "CWE-20"}},
		Cpes:         []models.NvdCpe{{CpeBase: cpeBase(c.version)}},
		References: []models.NvdReference{{Reference: models.Reference{
			Link: "https://example.com/advisories/" + c.id, Source: "security@example.com",
			Tags: "Vendor Advisory", Name: c.id + " advisory",
		}}},
		PublishedDate:    published,
		LastModifiedDate: modified,
	}
	// The writer keeps these bytes as the record's source, as it keeps the
	// published file of a real NVD record.
	src, err := json.Marshal(map[string]any{
		"id": c.id, "published": published.Format(time.RFC3339), "descriptions": rec.Descriptions,
	})
	if err != nil {
		panic(fmt.Sprintf("cvetest: encode %s: %v", c.id, err)) // fixed values; cannot happen
	}
	return rec, src
}

// paloalto is the invented advisory for CVE-2099-1001.
func paloalto() models.Paloalto {
	date := published
	return models.Paloalto{
		AdvisoryID:   "EXAMPLE-SA-2099-0001",
		CveID:        "CVE-2099-1001",
		Title:        "Widget Server: remote command execution through the admin API",
		Descriptions: []models.PaloaltoDescription{{Description: "An invented advisory about Example Corp Widget Server 1.0."}},
		Affected:     []models.PaloaltoProduct{{CpeBase: cpeBase("1.0")}},
		ProblemTypes: []models.PaloaltoProblemType{{CweID: "CWE-20"}},
		CVSSv3:       []models.PaloaltoCVSS3{{Cvss3: widgetCVEs[0].cvss3()}},
		Solutions:    []models.PaloaltoSolution{{Solution: "Upgrade to Widget Server 1.1."}},
		References: []models.PaloaltoReference{{Reference: models.Reference{
			Link: "https://example.com/advisories/EXAMPLE-SA-2099-0001", Source: "security@example.com",
			Tags: "Vendor Advisory", Name: "EXAMPLE-SA-2099-0001",
		}}},
		DatePublic: &date,
	}
}

// Steps returns the fetch steps of the nvd and paloalto feeds. A step builds
// its records afresh on every call, because the writer zeroes what it has
// been given.
func Steps() map[string]cve.FetchStep {
	return map[string]cve.FetchStep{
		cve.FeedNVD: func(ctx context.Context, emit cve.Emit) error {
			for _, c := range widgetCVEs {
				if err := ctx.Err(); err != nil {
					return err
				}
				rec, src := c.nvd()
				if err := emit(rec, src); err != nil {
					return err
				}
			}
			return nil
		},
		cve.FeedPaloAlto: func(ctx context.Context, emit cve.Emit) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			return emit(paloalto(), nil)
		},
	}
}
