package cveid

import (
	"regexp"
	"slices"
	"testing"
)

// Spec cve-source, "List CVE IDs": scenario "Numeric order", now the one rule
// every module sorts by (lift-shared-module-code design D5, O2).
func TestSortNumericOrder(t *testing.T) {
	got := []string{"CVE-2024-10000", "CVE-2023-99999", "CVE-2024-9999", "CVE-2024-0001"}
	Sort(got)
	want := []string{"CVE-2023-99999", "CVE-2024-0001", "CVE-2024-9999", "CVE-2024-10000"}
	if !slices.Equal(got, want) {
		t.Errorf("sorted = %v, want %v", got, want)
	}
}

// Design O2: OVAL's former strconv.Atoi comparator accepted any digit count
// and a sign, and treated a number past int64 as malformed. Under the shared
// rule only the API's form is numeric: everything else sorts after it, in
// byte order, and a long number is still a number.
func TestCompareMalformedAndEdges(t *testing.T) {
	got := []string{
		"CVE-2024-+5000",                // a sign: not the API's form
		"CVE-24-1000",                   // a two-digit year
		"CVE-2024-99999999999999999999", // past int64, still numeric
		"CVE-2024-1234",                 // equal number to the next, text breaks the tie
		"CVE-2024-01234",                // leading zero
		"EUVD-2024-1",                   // another scheme
		"CVE-2024-123",                  // a three-digit number
		"CVE-2023-10000",
	}
	Sort(got)
	want := []string{
		"CVE-2023-10000",
		"CVE-2024-01234",
		"CVE-2024-1234",
		"CVE-2024-99999999999999999999",
		"CVE-2024-+5000",
		"CVE-2024-123",
		"CVE-24-1000",
		"EUVD-2024-1",
	}
	if !slices.Equal(got, want) {
		t.Errorf("sorted =\n %v\nwant\n %v", got, want)
	}
	if Compare("CVE-2024-1234", "CVE-2024-1234") != 0 {
		t.Error("Compare of equal IDs is not 0")
	}
}

func TestValid(t *testing.T) {
	for id, want := range map[string]bool{
		"CVE-2024-10000": true,
		"CVE-2024-0001":  true,
		"CVE-2024-123":   false,
		"cve-2024-1234":  false,
		"CVE-24-1234":    false,
		"EUVD-2024-1":    false,
		" CVE-2024-1234": false,
		"CVE-2024-1234 ": false,
	} {
		if got := Valid(id); got != want {
			t.Errorf("Valid(%q) = %v, want %v", id, got, want)
		}
	}
}

// Pattern is what the Huma struct tags carry; it must compile and accept the
// same IDs as Valid.
func TestPatternMatchesValid(t *testing.T) {
	re := regexp.MustCompile(Pattern)
	for _, id := range []string{"CVE-2024-10000", "CVE-2024-123", "cve-2024-1234", "CVE-2024-1234 "} {
		if re.MatchString(id) != Valid(id) {
			t.Errorf("Pattern and Valid disagree on %q", id)
		}
	}
}
