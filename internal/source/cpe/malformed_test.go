package cpe

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// malformedValues are request values a client can send that no stored value
// looks like: whitespace only, very long, and dot-heavy (phase 2's lesson: a
// whitespace oval release reached goval's strings.Fields(rel)[0] and
// panicked the handler).
var malformedValues = []string{
	" ", "   ", "\t", " \t\n ",
	".", "..", "...", "a..b", ". .", strings.Repeat(".", 255), strings.Repeat(".", 256),
	strings.Repeat("v", 255), strings.Repeat("v", 256), strings.Repeat("x", 4096),
	strings.Repeat("é", 255), strings.Repeat("é", 256),
}

// pathValue escapes v as one path segment, dots included, so the mux does
// not resolve . and .. segments before the operation sees them.
func pathValue(v string) string { return strings.ReplaceAll(url.PathEscape(v), ".", "%2E") }

// Phase 3 ruling F13: every path and query parameter of the CPE operations,
// given a malformed value over published data, answers a 4xx problem+json
// or a 200 (empty for the pair reads), and never panics or answers 5xx.
func TestMalformedParameters(t *testing.T) {
	root := t.TempDir()
	publishParity(t, root, parityFeedOrder...)
	h := cpeHandler(t, newTestStore(t, root, allCPEFeeds))

	// anyStatus accepts any 4xx problem+json or a 200.
	const anyStatus = 0
	type request struct {
		path      string
		wantEmpty bool // a 200 must hold no item
		status    int  // the status the row must answer, or anyStatus
	}
	var reqs []request
	for _, v := range malformedValues {
		p, q := pathValue(v), url.QueryEscape(v)
		reqs = append(reqs,
			request{"/v1/cpes/" + p + "/x", true, anyStatus},
			request{"/v1/cpes/linux/" + p, true, anyStatus},
			request{"/v1/cpes/" + p + "/" + p, true, anyStatus},
			request{"/v1/cpes/search?title=" + q, false, anyStatus},
			request{"/v1/cpes/search?title=" + q + "&limit=1", false, anyStatus},
			request{"/v1/cpes/vendor-products?cursor=" + q, false, anyStatus},
			request{"/v1/cpes/linux/linux_kernel?cursor=" + q, false, anyStatus},
			request{"/v1/cpes/" + p + "/x?cursor=" + q, true, anyStatus},
			request{"/v1/cpes/search?title=go&limit=" + q, false, anyStatus},
			request{"/v1/cpes/vendor-products?limit=" + q, false, anyStatus},
		)
	}
	// title's maxLength:"128" boundary. Huma counts characters, not bytes,
	// so 128 two-byte characters pass.
	for _, b := range []struct {
		title  string
		status int
	}{
		{strings.Repeat("v", 128), http.StatusOK},
		{strings.Repeat("v", 129), http.StatusUnprocessableEntity},
		{strings.Repeat("é", 128), http.StatusOK},
		{strings.Repeat("é", 129), http.StatusUnprocessableEntity},
	} {
		reqs = append(reqs, request{"/v1/cpes/search?title=" + url.QueryEscape(b.title), false, b.status})
	}
	for _, r := range reqs {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, r.path, nil))
		if r.status != anyStatus && rec.Code != r.status {
			t.Errorf("GET %s = %d %s, want %d", r.path, rec.Code, rec.Body, r.status)
			continue
		}
		switch {
		case rec.Code >= 400 && rec.Code < 500:
			if !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/problem+json") {
				t.Errorf("GET %s = %d with Content-Type %q, want problem+json", r.path, rec.Code, rec.Header().Get("Content-Type"))
			}
		case rec.Code == http.StatusOK:
			var body struct {
				Items   []json.RawMessage `json:"items"`
				Matches []json.RawMessage `json:"matches"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Errorf("GET %s = 200 %s: %v", r.path, rec.Body, err)
			}
			if r.wantEmpty && len(body.Items) != 0 {
				t.Errorf("GET %s = 200 %s, want no item", r.path, rec.Body)
			}
		default:
			t.Errorf("GET %s = %d %s, want a 4xx or a 200", r.path, rec.Code, rec.Body)
		}
	}
}
