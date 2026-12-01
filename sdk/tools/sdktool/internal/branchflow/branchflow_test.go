package branchflow

import "testing"

func TestCheck(t *testing.T) {
	for _, tc := range []struct {
		scenario   string
		base, head string
		wantFail   bool
	}{
		{"Feature branch targets master", "master", "add-feature", true},
		{"Staging promoted to master", "master", "staging", false},
		{"Feature branch targets staging", "staging", "add-feature", false},
		{"No pull request to judge", "", "", false},
		{"No pull request to judge (a push has a head ref of its own)", "", "master", false},
	} {
		t.Run(tc.scenario, func(t *testing.T) {
			reason := Check(tc.base, tc.head)
			if tc.wantFail && reason == "" {
				t.Fatalf("Check(%q, %q) passed, want a failure", tc.base, tc.head)
			}
			if !tc.wantFail && reason != "" {
				t.Fatalf("Check(%q, %q) = %q, want a pass", tc.base, tc.head, reason)
			}
		})
	}
}

// Scenario: Feature branch targets master (the message names the rule)
func TestFailureNamesTheRule(t *testing.T) {
	if got, want := Check("master", "add-feature"), "only staging merges into master (ADR-0019)"; got != want {
		t.Fatalf("Check = %q, want %q", got, want)
	}
}
