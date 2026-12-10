// Package branchflow checks the branch flow of a pull request (capability
// ci-pipeline, ADR-0023): feature/<name> branches and Dependabot's
// dependabot/... branches merge into master, and master is never the source of a
// pull request.
package branchflow

import "strings"

const (
	// Master is the trunk and the source of truth that release tags are cut
	// from (ADR-0010).
	Master = "master"
	// FeaturePrefix starts the name of every work branch that may merge into
	// Master.
	FeaturePrefix = "feature/"
	// DependabotPrefix starts every branch Dependabot opens a pull request from,
	// whatever the ecosystem, so its update pull requests pass too.
	DependabotPrefix = "dependabot/"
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
	if base == Master && !hasNamedPrefix(head, FeaturePrefix) && !hasNamedPrefix(head, DependabotPrefix) {
		return "only " + FeaturePrefix + "<name> and " + DependabotPrefix + "... branches merge into " + Master + " (ADR-0023)"
	}
	return ""
}

// hasNamedPrefix reports whether branch starts with prefix and names something
// after it, so a bare "feature/" does not pass.
func hasNamedPrefix(branch, prefix string) bool {
	return strings.HasPrefix(branch, prefix) && len(branch) > len(prefix)
}
