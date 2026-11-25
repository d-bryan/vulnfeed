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
