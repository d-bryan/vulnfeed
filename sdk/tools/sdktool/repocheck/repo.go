// Package repocheck holds repository checks that are tests rather than
// subcommands (SPEC-005 section 4.2). They read the repository's own files.
package repocheck

import (
	"path/filepath"
	"runtime"
)

// root returns the repository root, three levels above this package.
func root() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}
