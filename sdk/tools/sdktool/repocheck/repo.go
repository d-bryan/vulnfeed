// Package repocheck holds repository checks that are tests rather than
// subcommands (SPEC-005 section 4.2). They read the repository's own files.
package repocheck

import (
	"path/filepath"
	"runtime"
)

// root returns the SDK's root directory, three levels above this package. In
// the monorepo that is sdk/, not the repository's top level.
func root() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}

// ciWorkflowFile is the CI workflow these checks hold to the Makefile and
// SPEC-005, relative to root(): the monorepo's root sdk.yml, which the root
// ci.yml calls (MR-SDK-010, MR-SDK-040).
const ciWorkflowFile = "../.github/workflows/sdk.yml"

// ciWorkflowPath returns the CI workflow's path.
func ciWorkflowPath() string {
	return filepath.Join(root(), filepath.FromSlash(ciWorkflowFile))
}
