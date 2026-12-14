// Package markers finds the test markers of SPEC-003 section 4.2: a comment line
// `op: <operationId>` above a contract test and `scenario: <title>` above a test
// that implements a scenario of capability sdk-scenarios.
package markers

import (
	"bufio"
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Marker is one marker comment.
type Marker struct {
	Kind  string // "op" or "scenario"
	Value string // the operationId or the scenario title
	File  string // slash-separated, relative to the scanned root
	Line  int
}

// InContract reports whether the marker's file sits in a "contract" folder.
func (m Marker) InContract() bool {
	parts := strings.Split(m.File, "/")
	for _, p := range parts[:len(parts)-1] {
		if p == "contract" {
			return true
		}
	}
	return false
}

// Target is the folder directly under tests/, the SDK target.
func (m Marker) Target() string {
	parts := strings.Split(m.File, "/")
	if len(parts) > 2 && parts[0] == "tests" {
		return parts[1]
	}
	return ""
}

var (
	line    = regexp.MustCompile(`^\s*(?://|#)\s*(op|scenario):\s*(.*?)\s*$`)
	skipped = map[string]bool{"node_modules": true, "target": true, "build": true, "dist": true, "__pycache__": true, ".venv": true, ".pytest_cache": true}
	sources = map[string]bool{".go": true, ".ts": true, ".java": true, ".py": true}
)

// Scan returns the markers in the source files under root/dir, in path and line order.
func Scan(root, dir string) ([]Marker, error) {
	var out []Marker
	err := walk(root, dir, func(path, rel string) error {
		found, err := scanFile(path, rel)
		out = append(out, found...)
		return err
	})
	return out, err
}

// Hit is one literal occurrence of a value in a source file.
type Hit struct {
	Value string
	File  string
	Line  int
}

// Literals returns every line of the source files under root/dir that holds one
// of values as a whole token (a KB number also right after "KB").
func Literals(root, dir string, values []string) ([]Hit, error) {
	if len(values) == 0 {
		return nil, nil
	}
	patterns := make([]*regexp.Regexp, len(values))
	for i, v := range values {
		patterns[i] = regexp.MustCompile(`(^|[^0-9A-Za-z_]|KB)` + regexp.QuoteMeta(v) + `($|[^0-9A-Za-z_])`)
	}
	var out []Hit
	err := walk(root, dir, func(path, rel string) error {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for n, text := range strings.Split(string(data), "\n") {
			for i, p := range patterns {
				if p.MatchString(text) {
					out = append(out, Hit{Value: values[i], File: rel, Line: n + 1})
				}
			}
		}
		return nil
	})
	return out, err
}

// walk calls fn for each source file under root/dir, skipping dependency and
// output folders; a missing dir is empty.
func walk(root, dir string, fn func(path, rel string) error) error {
	base := filepath.Join(root, filepath.FromSlash(dir))
	err := filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skipped[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if !sources[filepath.Ext(p)] {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		return fn(p, filepath.ToSlash(rel))
	})
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func scanFile(path, rel string) ([]Marker, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []Marker
	s := bufio.NewScanner(bytes.NewReader(data))
	s.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for n := 1; s.Scan(); n++ {
		if m := line.FindStringSubmatch(s.Text()); m != nil && m[2] != "" {
			out = append(out, Marker{Kind: m[1], Value: m[2], File: rel, Line: n})
		}
	}
	return out, s.Err()
}
