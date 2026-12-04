package store

// The blank import registers the pure-Go SQLite driver under the name Driver.
// Never import modernc.org/sqlite as well: both register "sqlite" and the
// second registration panics.
import _ "github.com/glebarez/go-sqlite"

// Driver is the database/sql driver name of the SQLite driver.
const Driver = "sqlite"
