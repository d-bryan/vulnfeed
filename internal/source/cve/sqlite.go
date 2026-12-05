package cve

import _ "embed"

// storeSchemaVersion is the version of the SQLite schema in sql/schema.sql.
// It is recorded in the generation's meta, and a change to the schema must
// raise it so a published generation is rebuilt.
const storeSchemaVersion = 1

// schemaSQL creates the tables of one CVE feed's generation. sqlc generates
// the sqlitedb package from the same file (make sqlc).
//
//go:embed sql/schema.sql
var schemaSQL string

// storeItem is the store item name of one feed: each feed is its own SQLite
// file, so a reload of one never touches another.
func storeItem(feed string) string {
	return feed
}
