package oval

import (
	"path/filepath"
	"reflect"
	"testing"

	ovalconfig "github.com/vulsio/goval-dictionary/config"
	"github.com/vulsio/goval-dictionary/models"
)

// releaseRuleHashes are the SHA-256 sums of the goval db/db.go functions
// pages.go follows: how goval reduces a release before every read, and how
// it filters Red Hat's packages (design D16, O9). On a goval bump this test
// fails when one changed: review the diff, carry it into pages.go, then
// update the sums.
var releaseRuleHashes = map[string]string{
	"formatFamilyAndOSVer": "4d380af0bde201bc705b79c23acdf2c383958b6aee9de06fa835b9548c88dbc4",
	"major":                "225405015d20ce2b413a3cae89916c1012a86c1ab365cda3787f8cf6a6c6f6b0",
	"majorDotMinor":        "dcdc8d7baa1a55523c51f6d4194fc5d49b9d53fdbf368b8ea0d17ae57324bb32",
	"getAmazonLinuxVer":    "0ecc775970f477dc2afe0087d679865f6cd51f40f533f41ff8df786ba88df2a3",
	"filterByRedHatMajor":  "e44d38d3926404e3517e512ae6f46135eacc19171c52db6f4e065ccf67f5d584",
}

func TestReleaseRulesMatchUpstream(t *testing.T) {
	checkPort(t, upstreamDecls(t, filepath.Join(upstreamDir(t), "db"), "db.go"), releaseRuleHashes, "pages.go", "releaseRuleHashes")
}

// Design D16: the release a read uses, as goval's formatFamilyAndOSVer
// gives it for our families.
func TestNormalizeRelease(t *testing.T) {
	for _, tc := range []struct{ family, in, want string }{
		{ovalconfig.Debian, "12", "12"},
		{ovalconfig.Debian, "12.4", "12"},
		{ovalconfig.RedHat, "9.3", "9"},
		{ovalconfig.Oracle, "10", "10"},
		{ovalconfig.Fedora, "45", "45"},
		{ovalconfig.Ubuntu, "24.04", "24.04"},
		{ovalconfig.Alpine, "3.24", "3.24"},
		{ovalconfig.SUSEEnterpriseServer, "15.7", "15.7"},
		{ovalconfig.OpenSUSELeap, "16.0", "16.0"},
		{ovalconfig.Amazon, "2023", "2023"},
		{ovalconfig.Amazon, "2022", "2022"},
		{ovalconfig.Amazon, "2", "2"},
		{ovalconfig.Amazon, "2018.03", "1"},
	} {
		if got := normalizeRelease(tc.family, tc.in); got != tc.want {
			t.Errorf("normalizeRelease(%s, %s) = %s, want %s", tc.family, tc.in, got, tc.want)
		}
	}
}

// Design D16: Red Hat's packages of other majors are dropped, as goval's
// filterByRedHatMajor does; unfixed ones stay.
func TestFilterByRedHatMajor(t *testing.T) {
	in := []models.Package{
		{Name: "a", Version: "0:1.0-1.el9"},
		{Name: "b", Version: "0:1.0-1.el8"},
		{Name: "c", Version: "1:20.11.1-1.module+el9.3.0+21304+5a44a1e8"},
		{Name: "d", NotFixedYet: true},
	}
	want := []models.Package{in[0], in[2], in[3]}
	if got := filterByRedHatMajor(in, "9"); !reflect.DeepEqual(got, want) {
		t.Errorf("filterByRedHatMajor = %+v, want %+v", got, want)
	}
}
