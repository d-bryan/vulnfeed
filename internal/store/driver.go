package store

// The blank import registers modernc.org/sqlite, a pure-Go SQLite, under the
// name Driver, so the binary builds with CGO_ENABLED=0. Every URI fileURI
// builds starts with "file:", which modernc passes to sqlite3_open_v2 whole
// with SQLITE_OPEN_URI set, so SQLite itself applies mode=ro and immutable=1;
// a plain path would have its query stripped and open read-write. Each
// _pragma value runs as given, with PRAGMA prepended.
import _ "modernc.org/sqlite"

// Driver is the database/sql driver name modernc.org/sqlite registers.
const Driver = "sqlite"
