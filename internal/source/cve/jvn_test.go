package cve

import (
	"reflect"
	"testing"

	"github.com/vulsio/go-cve-dictionary/models"
)

// fxJvn sets every JVN field the mapper reads.
var fxJvn = models.Jvn{
	CveID:            "CVE-2024-3400",
	Title:            "PAN-OS GlobalProtect command injection",
	Summary:          "PAN-OS contains an OS command injection vulnerability.",
	JvnLink:          "https://jvndb.jvn.jp/ja/contents/2024/JVNDB-2024-000001.html",
	JvnID:            "JVNDB-2024-000001",
	Cvss2:            models.JvnCvss2{Cvss2: fxCvss2},
	Cvss3:            models.JvnCvss3{Cvss3: fxCvss3},
	Cpes:             []models.JvnCpe{{CpeBase: fxCpe}},
	References:       []models.JvnReference{{Reference: fxReference}},
	Certs:            []models.JvnCert{{Cert: fxCert}},
	PublishedDate:    fxPublished,
	LastModifiedDate: fxModified,
}

func init() {
	coverageRoots = append(coverageRoots, coverageRoot{
		slice: "Jvns",
		typ:   reflect.TypeFor[models.Jvn](),
		mapped: concat(
			[]string{"CveID", "Title", "Summary", "JvnLink", "JvnID", "PublishedDate", "LastModifiedDate"},
			under("Cvss2.Cvss2", cvss2Paths),
			under("Cvss3.Cvss3", cvss3Paths),
			under("Cpes.CpeBase", cpeBasePaths),
			under("References.Reference", referencePaths),
			under("Certs.Cert", certPaths),
		),
		fixtures: []any{fxJvn},
	})
}

// TEST-008: the JVN mapping as golden JSON.
func TestGoldenJvn(t *testing.T) {
	golden(t, "jvn", mapJvn(fxJvn))
}

// A JVN entry without CVSS assessments omits both.
func TestMapJvnNoCvss(t *testing.T) {
	if got := mapJvn(models.Jvn{JvnID: "JVNDB-2024-000002"}); got.Cvss2 != nil || got.Cvss3 != nil {
		t.Errorf("cvss2 = %+v, cvss3 = %+v; want nil", got.Cvss2, got.Cvss3)
	}
}
