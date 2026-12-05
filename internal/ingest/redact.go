package ingest

import (
	"net/url"
	"regexp"
	"strings"
)

const redacted = "REDACTED"

var (
	// urlUserinfo matches the userinfo of any URL: scheme://userinfo@ .
	urlUserinfo = regexp.MustCompile(`([A-Za-z][A-Za-z0-9+.\-]*://)[^/?#\s@]+@`)
	// kvPassword matches a keyword-form password: password=value or
	// password='quoted value'.
	kvPassword = regexp.MustCompile(`(?i)(\bpassword\s*=\s*)('(?:[^'\\]|\\.)*'|\S+)`)
)

// The shapes in which an error can name where a host, a database or a file
// is (design D6). PostgreSQL is gone, but an upstream or Go's net package
// still gives these shapes, so every pattern stays.
var location = []struct {
	re   *regexp.Regexp
	repl string
}{
	// Upstream OpenDB: "dbpath: <dsn>, err: ..." (go-cve v0.16.2, go-cpe
	// v0.10.0 and goval v0.15.3 db/rdb.go).
	{regexp.MustCompile(`(dbpath: ).*?(, err: |$)`), "${1}" + redacted + "${2}"},
	// A URL DSN: its authority and path; the query, such as search_path, stays.
	{regexp.MustCompile(`(?i)\b(postgres(?:ql)?://)[^\s?,]*`), "${1}" + redacted},
	// Keyword values, also the PostgreSQL driver's "failed to connect to `user=… database=…`".
	{regexp.MustCompile("(?i)\\b(host|hostaddr|port|dbname|database|user)\\s*=\\s*('(?:[^'\\\\]|\\\\.)*'|[^\\s`]+)"), "${1}=" + redacted},
	// The PostgreSQL driver's per-address prefix: "<addr>:<port> (<host>): "
	// (pgx v5.13.0, its connection-error type).
	{regexp.MustCompile(`(?:\[[0-9A-Fa-f:.]+\]|[^\s()\[\]]+):\d+ \([^()\s]*\): `), redacted + ": "},
	// Go's net errors: "dial tcp <addr>: " and "lookup <host>[ on <addr>]: ".
	{regexp.MustCompile(`(dial (?:tcp[46]?|udp[46]?|unix) )\S+?(:\s|$)`), "${1}" + redacted + "${2}"},
	{regexp.MustCompile(`(lookup )\S+?(?: on \S+?)?(:\s|$)`), "${1}" + redacted + "${2}"},
}

// newRedactors returns two functions that clean an error message (design
// D6, owner decision O1):
//
//   - forLog removes credentials, for log lines (spec ingest-runs,
//     "Recorded errors carry no secrets"). Logs keep hosts, ports and
//     paths, so an operator can tell what failed.
//   - forRecord also removes every shape in location, for the error stored
//     as lastError, which /v1/sources serves without authentication (spec
//     source-status, "Recorded errors name no database location"). The
//     proxy's host stays.
func newRedactors(httpProxy string) (forLog, forRecord func(string) string) {
	forLog = newRedactor(httpProxy)
	return forLog, func(s string) string {
		s = forLog(s)
		for _, l := range location {
			s = l.re.ReplaceAllString(s, l.repl)
		}
		return s
	}
}

// newRedactor returns a function that removes credentials from an error
// message before it is logged or recorded (spec ingest-runs, "Recorded
// errors carry no secrets"). It works in two ways, so that no encoding of a
// secret slips through:
//
//   - by structure: the userinfo of every URL, and every keyword-form
//     password= value, whatever their content;
//   - by value: the proxy's credentials, in their raw, percent-encoded and
//     as-written forms, matched case-insensitively (percent-escapes may be
//     upper or lower case).
func newRedactor(httpProxy string) func(string) string {
	var secrets []string
	addPassword := func(p string) {
		if p == "" {
			return
		}
		userinfo := strings.TrimPrefix(url.UserPassword("x", p).String(), "x:")
		secrets = append(secrets, p, url.QueryEscape(p), url.PathEscape(p), userinfo)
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
