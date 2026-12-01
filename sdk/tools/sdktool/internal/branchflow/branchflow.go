// Package branchflow checks the branch flow of a pull request (capability
// ci-pipeline, ADR-0019): feature branches merge into staging, and only staging
// is promoted to master.
package branchflow

const (
	// Staging is the only branch that merges into Master.
	Staging = "staging"
	// Master is the source of truth that release tags are cut from (ADR-0010).
	Master = "master"
)

// Check returns why a pull request from head into base breaks the branch flow,
// or "" when it does not. An empty base means there is no pull request to judge
// (a push, or a local run), which passes.
func Check(base, head string) string {
	if base == Master && head != Staging {
		return "only " + Staging + " merges into " + Master + " (ADR-0019)"
	}
	return ""
}
