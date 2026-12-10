package branchflow

import "testing"

func TestCheck(t *testing.T) {
	for _, tc := range []struct {
		scenario   string
		base, head string
		wantFail   bool
	}{
		{"Feature branch targets master", "master", "feature/add-feature", false},
		{"Dependabot branch targets master", "master", "dependabot/github_actions/actions/checkout-7.0.2", false},
		{"Branch without the feature prefix targets master", "master", "add-feature", true},
		{"Branch without the feature prefix targets master (the retired staging branch)", "master", "staging", true},
		{"Branch without the feature prefix targets master (an empty feature name)", "master", "feature/", true},
		{"Branch without the feature prefix targets master (an empty Dependabot name)", "master", "dependabot/", true},
		{"Branch without the feature prefix targets master (a prefix that only looks like Dependabot's)", "master", "dependabot-bump", true},
		{"Master as the source of a pull request", "master", "master", true},
		{"Master as the source of a pull request (into another branch)", "feature/add-feature", "master", true},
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

// Scenarios: Branch without the feature prefix targets master; Master as the
// source of a pull request (each message names its rule)
func TestFailureNamesTheRule(t *testing.T) {
	for _, tc := range []struct{ base, head, want string }{
		{"master", "add-feature", "only feature/<name> and dependabot/... branches merge into master (ADR-0023)"},
		{"master", "master", "master is never the source of a pull request (ADR-0023)"},
	} {
		if got := Check(tc.base, tc.head); got != tc.want {
			t.Errorf("Check(%q, %q) = %q, want %q", tc.base, tc.head, got, tc.want)
		}
	}
}
