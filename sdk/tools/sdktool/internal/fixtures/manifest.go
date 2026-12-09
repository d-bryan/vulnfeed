package fixtures

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/lock"
)

// Manifest is the identity of a snapshot data directory (ADR-0022): the
// SHA-256 of one "<relative path> <size>" line per regular file, sorted by
// path. Generation names are unique per load and their files never change, so
// paths and sizes tell snapshots apart without reading gigabytes.
func Manifest(dir string) (string, error) {
	var lines []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		lines = append(lines, fmt.Sprintf("%s %d\n", filepath.ToSlash(rel), info.Size()))
		return nil
	})
	if err != nil {
		return "", err
	}
	if len(lines) == 0 {
		return "", errors.New(dir + " holds no file")
	}
	sort.Strings(lines)
	return lock.SHA256([]byte(strings.Join(lines, ""))), nil
}
