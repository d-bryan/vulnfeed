package ingest

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

const redacted = "REDACTED"

var (
	// urlUserinfo matches the userinfo of any URL: scheme://userinfo@ .
	urlUserinfo = regexp.MustCompile(`([A-Za-z][A-Za-z0-9+.\-]*://)[^/?#\s@]+@`)
	// kvPassword matches a keyword-form password: password=value or
	// password='quoted value'.
	kvPassword = regexp.MustCompile(`(?i)(\bpassword\s*=\s*)('(?:[^'\\]|\\.)*'|\S+)`)
)

// The shapes in which an error can name where the database is (design D6).
var location = []struct {
	re   *regexp.Regexp
	repl string
}{
	// Upstream OpenDB: "dbpath: <dsn>, err: ..." (go-cve v0.16.2, go-cpe
	// v0.10.0 and goval v0.15.3 db/rdb.go).
	{regexp.MustCompile(`(dbpath: ).*?(, err: |$)`), "${1}" + redacted + "${2}"},
	// A URL DSN: its authority and path; the query, such as search_path, stays.
	{regexp.MustCompile(`(?i)\b(postgres(?:ql)?://)[^\s?,]*`), "${1}" + redacted},
	// Keyword values, also pgconn's "failed to connect to `user=… database=…`".
	{regexp.MustCompile("(?i)\\b(host|hostaddr|port|dbname|database|user)\\s*=\\s*('(?:[^'\\\\]|\\\\.)*'|[^\\s`]+)"), "${1}=" + redacted},
	// pgconn's per-address prefix: "<addr>:<port> (<host>): " (pgx v5.13.0
	// pgconn/errors.go).
	{regexp.MustCompile(`(?:\[[0-9A-Fa-f:.]+\]|[^\s()\[\]]+):\d+ \([^()\s]*\): `), redacted + ": "},
	// Go's net errors: "dial tcp <addr>: " and "lookup <host>[ on <addr>]: ".
	{regexp.MustCompile(`(dial (?:tcp[46]?|udp[46]?|unix) )\S+?(:\s|$)`), "${1}" + redacted + "${2}"},
	{regexp.MustCompile(`(lookup )\S+?(?: on \S+?)?(:\s|$)`), "${1}" + redacted + "${2}"},
}

// newRedactors returns two functions that clean an error message (design
// D6, owner decision O1):
//
//   - forLog removes credentials, for log lines (spec ingest-runs,
//     "Recorded errors carry no secrets"). Logs keep the database host,
//     port, database and role, so an operator can tell where ingest
//     connected (spec database-setup).
//   - forRecord also removes where the database is: the ingest connection's
//     host, port, database and role, in every form a connection string or
//     connection error carries them, for the error stored as lastError,
//     which /v1/sources serves without authentication (spec source-status,
//     "Recorded errors name no database location"). The proxy's host is not
//     the database's location and stays.
func newRedactors(ingestDSN, httpProxy string) (forLog, forRecord func(string) string) {
	forLog = newRedactor(ingestDSN, httpProxy)
	values := locationValues(ingestDSN)
	return forLog, func(s string) string {
		s = forLog(s)
		for _, l := range location {
			s = l.re.ReplaceAllString(s, l.repl)
		}
		for _, v := range values {
			s = v.ReplaceAllString(s, "${1}"+redacted+"${2}")
		}
		return s
	}
}

// locationValues matches, by value, the hosts, database and role of
// ingestDSN wherever they stand alone in a message. Unix socket directories
// (hosts that start with "/", which pgconn also adds as defaults) are left
// out, so file paths in messages stay readable.
func locationValues(ingestDSN string) []*regexp.Regexp {
	cfg, err := pgconn.ParseConfig(ingestDSN)
	if err != nil {
		return nil
	}
	vals := []string{cfg.User, cfg.Database, cfg.Host}
	for _, f := range cfg.Fallbacks {
		vals = append(vals, f.Host)
	}
	var out []*regexp.Regexp
	seen := map[string]bool{}
	for _, v := range vals {
		if v == "" || strings.HasPrefix(v, "/") || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, regexp.MustCompile(`(?i)(^|[^A-Za-z0-9_-])`+regexp.QuoteMeta(v)+`($|[^A-Za-z0-9_-])`))
	}
	return out
}

// newRedactor returns a function that removes credentials from an error
// message before it is logged or recorded (spec ingest-runs, "Recorded
// errors carry no secrets"). It works in two ways, so that no encoding of a
// secret slips through:
//
//   - by structure: the userinfo of every URL, and every keyword-form
//     password= value, whatever their content;
//   - by value: the database password and the proxy's credentials, in their
//     raw, percent-encoded and as-written forms, matched case-insensitively
//     (percent-escapes may be upper or lower case).
func newRedactor(ingestDSN, httpProxy string) func(string) string {
	var secrets []string
	addPassword := func(p string) {
		if p == "" {
			return
		}
		userinfo := strings.TrimPrefix(url.UserPassword("x", p).String(), "x:")
		secrets = append(secrets, p, url.QueryEscape(p), url.PathEscape(p), userinfo)
	}
	if cfg, err := pgconn.ParseConfig(ingestDSN); err == nil {
		addPassword(cfg.Password)
	}
	if raw := rawUserinfo(httpProxy); raw != "" {
		secrets = append(secrets, raw)
		if u, err := url.Parse(httpProxy); err == nil && u.User != nil {
			secrets = append(secrets, u.User.String())
			if p, ok := u.User.Password(); ok {
				addPassword(p)
			}
		}
	}

	var patterns []*regexp.Regexp
	for _, s := range secrets {
		if s != "" {
			patterns = append(patterns, regexp.MustCompile(`(?i)`+regexp.QuoteMeta(s)))
		}
	}
	return func(s string) string {
		s = urlUserinfo.ReplaceAllString(s, "${1}"+redacted+"@")
		s = kvPassword.ReplaceAllString(s, "${1}"+redacted)
		for _, p := range patterns {
			s = p.ReplaceAllLiteralString(s, redacted)
		}
		return s
	}
}

// rawUserinfo returns the userinfo of rawURL exactly as written, or "".
func rawUserinfo(rawURL string) string {
	_, rest, ok := strings.Cut(rawURL, "://")
	if !ok {
		return ""
	}
	if i := strings.IndexAny(rest, "/?#"); i >= 0 {
		rest = rest[:i]
	}
	at := strings.LastIndex(rest, "@")
	if at < 0 {
		return ""
	}
	return rest[:at]
}

// RedactProxy returns httpProxy without its credentials, for logging.
func RedactProxy(httpProxy string) string {
	u, err := url.Parse(httpProxy)
	if err != nil || u.User == nil {
		return httpProxy
	}
	u.User = nil
	return u.String()
}
