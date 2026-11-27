// Package up stands in for an upstream package whose unexported functions
// a module links.
package up

import "example.com/other"

// DB is a type up declares.
type DB interface{ Name() string }

// Model is another.
type Model struct{ ID string }

func newDB(dbType string) (DB, error) { return nil, nil }

func match(uri string, m Model, rows ...*Model) (exact, rough bool, err error) {
	return false, false, nil
}

func pair(a, b string) (bool, error) { return false, nil }

func load(m other.Model, opts map[string][]byte) error { return nil }
