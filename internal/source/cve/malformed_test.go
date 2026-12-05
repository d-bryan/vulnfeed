package cve

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// malformedValues are request values a client can send that no stored value
// looks like: whitespace only, very long, and dot-heavy (phase 2's lesson:
// a whitespace oval release reached goval's strings.Fields(rel)[0] and
// panicked the handler).
var malformedValues = []string{
	" ", "   ", "\t", " \t\n ",
	".", "..", "...", "a..b", ". .", strings.Repeat(".", 255), strings.Repeat(".", 256),
	strings.Repeat("v", 255), strings.Repeat("v", 256), strings.Repeat("x", 4096),
	"cpe:/a:" + strings.Repeat(".", 300), "cpe:/" + strings.Repeat(":", 300), "cpe:/a:acme:" + strings.Repeat("x", 4096),
	"cpe:/a:...:...:...", "cpe:/ :  : ", "cpe:2.3:" + strings.Repeat(".", 300),
}

// pathValue escapes v as one path segment, dots included, so the mux does
// not resolve . and .. segments before the operation sees them.
func pathValue(v string) string { return strings.ReplaceAll(url.PathEscape(v), ".", "%2E") }

// Phase 3 ruling F13, for cve: the cveId path value, the batch body's IDs
// and the cpe of both list operations, given a malformed value over the
// published "all" scenario, answer a 4xx problem+json, and never panic or
// answer 5xx. A cpe that parses as a CPE 2.2 URI may answer 200.
func TestMalformedParameters(t *testing.T) {
	root := t.TempDir()
	publishParity(t, root, parityFeedOrder...)
	h := cveHandler(t, newTestStore(t, root, parityAll))

	type request struct {
		method, path, body string
		okAllowed          bool // a 200 is a correct answer too
	}
	var reqs []request
	for _, v := range malformedValues {
		body, err := json.Marshal(map[string][]string{"cveIds": {v}})
		if err != nil {
			t.Fatal(err)
		}
		mixed, err := json.Marshal(map[string][]string{"cveIds": {"CVE-2024-3400", v}})
		if err != nil {
			t.Fatal(err)
		}
		q := url.QueryEscape(v)
		parses := validCpe(v)
		reqs = append(reqs,
			request{http.MethodGet, "/v1/cves/" + pathValue(v), "", false},
			request{http.MethodPost, "/v1/cves/batch", string(body), false},
			request{http.MethodPost, "/v1/cves/batch", string(mixed), false},
			request{http.MethodGet, "/v1/cves/ids?cpe=" + q, "", parses},
			request{http.MethodGet, "/v1/cves/ids?cpe=" + q + "&limit=1", "", parses},
			request{http.MethodGet, "/v1/cves/by-cpe?cpe=" + q, "", parses},
			request{http.MethodGet, "/v1/cves/by-cpe?cpe=" + q + "&limit=1", "", parses},
		)
	}
	for _, r := range reqs {
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), r.method, r.path, strings.NewReader(r.body))
		if r.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		h.ServeHTTP(rec, req)
		switch {
		case rec.Code >= 400 && rec.Code < 500:
			if !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/problem+json") {
				t.Errorf("%s %s = %d with Content-Type %q, want problem+json", r.method, r.path, rec.Code, rec.Header().Get("Content-Type"))
			}
		case rec.Code == http.StatusOK && r.okAllowed:
		default:
			t.Errorf("%s %s %.80s = %d %.200s, want a 4xx problem", r.method, clipPath(r.path), r.body, rec.Code, rec.Body)
		}
	}
}

// clipPath shortens a request path for a failure message.
func clipPath(p string) string {
	if len(p) > 120 {
		return p[:120] + "..."
	}
	return p
}
