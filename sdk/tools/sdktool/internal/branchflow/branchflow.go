// Package branchflow checks the branch flow of a pull request (capability
// ci-pipeline, ADR-0023): feature/<name> branches merge into master, and master
// is never the source of a pull request.
package branchflow

import "strings"

const (
	// Master is the trunk and the source of truth that release tags are cut
	// from (ADR-0010).
	Master = "master"
	// FeaturePrefix starts the name of every branch that may merge into Master.
	FeaturePrefix = "feature/"
)

// Check returns why a pull request from head into base breaks the branch flow,
// or "" when it does not. An empty base means there is no pull request to judge
// (a push, or a local run), which passes.
func Check(base, head string) string {
	if base == "" {
		return ""
	}
	if head == Master {
		return Master + " is never the source of a pull request (ADR-0023)"
	}
	if base == Master && (!strings.HasPrefix(head, FeaturePrefix) || head == FeaturePrefix) {
		return "only " + FeaturePrefix + "<name> branches merge into " + Master + " (ADR-0023)"
	}
	return ""
}
