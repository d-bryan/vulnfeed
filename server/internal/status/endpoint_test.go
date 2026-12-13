package status_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/d-bryan/vulnfeed/server/internal/api"
	"github.com/d-bryan/vulnfeed/server/internal/status"
)

var now = time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)

const week = 7 * 24 * time.Hour

func endpoint(items []status.Item, list func(context.Context) ([]status.Record, error)) status.Endpoint {
	return status.Endpoint{Items: items, StaleAfter: week, List: list, Now: func() time.Time { return now }}
}

func newAPI(t *testing.T, e status.Endpoint) *api.API {
	t.Helper()
	a, err := api.New(status.Register(e))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func get(t *testing.T, a *api.API) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	a.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/sources", nil))
	return rec
}

func docs(t *testing.T, a *api.API) map[string]map[string]any {
	t.Helper()
	v31, err := a.OpenAPI().MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	v30, err := a.OpenAPI().Downgrade()
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]map[string]any{}
	for name, b := range map[string][]byte{"3.1": v31, "3.0.3": v30} {
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		out[name] = m
	}
	return out
}

// Spec source-status, "List sources endpoint" (design D10): listSources,
// tag meta, 200 SourceList with required, nullable items of SourceStatus,
// the status enum, and a documented 503 problem.
func TestListSourcesOperation(t *testing.T) {
	a := newAPI(t, endpoint(nil, nil))
	for version, doc := range docs(t, a) {
		op := doc["paths"].(map[string]any)["/v1/sources"].(map[string]any)["get"].(map[string]any)
		if op["operationId"] != "listSources" {
			t.Errorf("%s: operationId = %v", version, op["operationId"])
		}
		if tags, _ := op["tags"].([]any); len(tags) != 1 || tags[0] != "meta" {
			t.Errorf("%s: tags = %v, want [meta]", version, op["tags"])
		}
		responses := op["responses"].(map[string]any)
		ref := responses["200"].(map[string]any)["content"].(map[string]any)["application/json"].(map[string]any)["schema"].(map[string]any)["$ref"]
		if ref != "#/components/schemas/SourceList" {
			t.Errorf("%s: 200 schema = %v, want SourceList", version, ref)
		}
		r503, ok := responses["503"].(map[string]any)
		if !ok {
			t.Fatalf("%s: no documented 503", version)
		}
		if ref := r503["content"].(map[string]any)["application/problem+json"].(map[string]any)["schema"].(map[string]any)["$ref"]; ref != "#/components/schemas/ErrorModel" {
			t.Errorf("%s: 503 schema = %v, want ErrorModel", version, ref)
		}

		schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
		list := schemas["SourceList"].(map[string]any)
		if req, _ := list["required"].([]any); !slices.Contains(req, any("items")) {
			t.Errorf("%s: SourceList.required = %v", version, list["required"])
		}
		items := list["properties"].(map[string]any)["items"].(map[string]any)
		nullable := items["nullable"] == true
		if typ, ok := items["type"].([]any); ok {
			nullable = slices.Contains(typ, any("null"))
		}
		if !nullable {
			t.Errorf("%s: SourceList.items is not nullable: %v", version, items)
		}
		if ref := items["items"].(map[string]any)["$ref"]; ref != "#/components/schemas/SourceStatus" {
			t.Errorf("%s: items reference %v, want SourceStatus", version, ref)
		}

		ss := schemas["SourceStatus"].(map[string]any)
		props := ss["properties"].(map[string]any)
		for _, f := range []string{"source", "feed", "release", "enabled", "status", "lastSuccessAt", "lastAttemptAt", "lastError", "upstreamVersion"} {
			if _, ok := props[f]; !ok {
				t.Errorf("%s: SourceStatus has no %s", version, f)
			}
		}
		req, _ := ss["required"].([]any)
		for _, f := range []string{"source", "enabled", "status"} {
			if !slices.Contains(req, any(f)) {
				t.Errorf("%s: SourceStatus.required = %v, missing %s", version, req, f)
			}
		}
		enum, _ := props["status"].(map[string]any)["enum"].([]any)
		if !slices.Equal(enum, []any{"disabled", "never-loaded", "ok", "stale", "unavailable"}) {
			t.Errorf("%s: status enum = %v", version, enum)
		}
	}
}

// Spec source-status, scenario "No sources known".
func TestListSourcesNoSources(t *testing.T) {
	a := newAPI(t, endpoint(nil, func(context.Context) ([]status.Record, error) { return nil, nil }))
	rec := get(t, a)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	var body struct{ Items []json.RawMessage }
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body.Items) != 0 {
		t.Errorf("body = %s, want items empty or null", rec.Body)
	}
}

// Spec source-status, scenario "Configured items listed" and "Reported state
// is derived when read": source order, states, times, omitted fields.
func TestListSourcesOrderAndStates(t *testing.T) {
	loaded := now.Add(-8 * 24 * time.Hour)
	items := []status.Item{
		{Source: "s", Feed: "a", Enabled: true},
		{Source: "s", Feed: "b", Enabled: true},
		{Source: "o", Feed: "debian", Release: "13", Enabled: true, StaleAfter: 30 * 24 * time.Hour},
		{Source: "m", Enabled: false},
	}
	records := []status.Record{
		{Source: "s", Feed: "a", LastAttemptAt: loaded, LastSuccessAt: loaded, UpstreamVersion: "v1"},
		{Source: "o", Feed: "debian", Release: "13", LastAttemptAt: now, LastSuccessAt: loaded, LastError: "404"},
		{Source: "gone", Feed: "x", LastAttemptAt: now, LastSuccessAt: now},
	}
	a := newAPI(t, endpoint(items, func(context.Context) ([]status.Record, error) { return records, nil }))
	rec := get(t, a)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	var body struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Items) != 4 {
		t.Fatalf("items = %v, want 4 (the unconfigured record is not listed)", body.Items)
	}
	want := []struct{ source, feed, state string }{
		{"s", "a", "stale"}, {"s", "b", "never-loaded"}, {"o", "debian", "unavailable"}, {"m", "", "disabled"},
	}
	for i, w := range want {
		got := body.Items[i]
		if got["source"] != w.source || (w.feed != "" && got["feed"] != w.feed) || got["status"] != w.state {
			t.Errorf("item %d = %v, want %s/%s %s", i, got, w.source, w.feed, w.state)
		}
	}
	if b := body.Items[1]; b["lastSuccessAt"] != nil || b["lastAttemptAt"] != nil || b["release"] != nil {
		t.Errorf("never-loaded item has times or release: %v", b)
	}
	if m := body.Items[3]; m["feed"] != nil || m["release"] != nil {
		t.Errorf("empty feed and release are not omitted: %v", m)
	}
	if o := body.Items[2]; o["lastError"] != "404" || o["release"] != "13" || o["lastSuccessAt"] == nil {
		t.Errorf("unavailable item = %v, want its error, release and last success", o)
	}
	if s := body.Items[0]; s["upstreamVersion"] != "v1" || s["enabled"] != true {
		t.Errorf("item a = %v", s)
	}
}

// Spec source-status, "Status needs the database", now the status files: a
// read error, or no reader at all (spec), gives 503 problem+json that names
// what failed without a path or connection details, and a read error is
// logged with its cause (fix-api-data-edge-cases D3).
func TestListSourcesReadError(t *testing.T) {
	const cause = "dial tcp 10.0.0.9:5432 user=vulnfeed_serve password=s3cret: refused"
	for name, tc := range map[string]struct {
		list   func(context.Context) ([]status.Record, error)
		detail string
	}{
		"read error": {
			list: func(context.Context) ([]status.Record, error) {
				return nil, errors.New(cause)
			},
			detail: "source status is unavailable: the status files in storage.dir cannot be read",
		},
		"no reader": {detail: "source status is unavailable: storage.dir is not configured"},
	} {
		list := tc.list
		t.Run(name, func(t *testing.T) {
			var logs bytes.Buffer
			e := endpoint([]status.Item{{Source: "s", Feed: "a", Enabled: true}}, list)
			e.Logger = slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
			rec := get(t, newAPI(t, e))
			if rec.Code != http.StatusServiceUnavailable {
				t.Fatalf("status = %d, want 503", rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/problem+json") {
				t.Errorf("content type = %q", ct)
			}
			var problem struct{ Detail string }
			if err := json.Unmarshal(rec.Body.Bytes(), &problem); err != nil || problem.Detail != tc.detail {
				t.Errorf("detail = %q (%v), want %q", problem.Detail, err, tc.detail)
			}
			for _, leak := range []string{"10.0.0.9", "vulnfeed_serve", "s3cret"} {
				if strings.Contains(rec.Body.String(), leak) {
					t.Errorf("body leaks %q: %s", leak, rec.Body)
				}
			}
			if list == nil {
				return
			}
			lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
			if len(lines) != 1 {
				t.Fatalf("log = %q, want one line", logs.String())
			}
			var line map[string]any
			if err := json.Unmarshal([]byte(lines[0]), &line); err != nil {
				t.Fatal(err)
			}
			if line["level"] != "ERROR" || !strings.Contains(fmt.Sprint(line["error"]), cause) {
				t.Errorf("log line = %v, want an ERROR with the cause", line)
			}
		})
	}
}

// A cancelled request is not a server fault: the read error is logged at
// DEBUG only (fix-api-data-edge-cases D3; bound-serve-database-access CR-033).
func TestListSourcesCancelledLogsDebug(t *testing.T) {
	var logs bytes.Buffer
	e := endpoint([]status.Item{{Source: "s", Feed: "a", Enabled: true}},
		func(ctx context.Context) ([]status.Record, error) { return nil, ctx.Err() })
	e.Logger = slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	a := newAPI(t, e)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	rec := httptest.NewRecorder()
	a.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, "/v1/sources", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", rec.Code)
	}
	if strings.Contains(logs.String(), `"level":"ERROR"`) || !strings.Contains(logs.String(), `"level":"DEBUG"`) {
		t.Errorf("log = %q, want a DEBUG line and no ERROR", logs.String())
	}
}

// Spec source-status, "Sources before the first ingest": scenario "Fresh
// deployment". With no records every configured item is never-loaded, or
// disabled, with no times.
func TestListSourcesFreshDeployment(t *testing.T) {
	items := []status.Item{
		{Source: "s", Feed: "a", Enabled: true},
		{Source: "s", Feed: "b", Enabled: false},
		{Source: "m", Enabled: true},
	}
	a := newAPI(t, endpoint(items, func(context.Context) ([]status.Record, error) { return nil, nil }))
	rec := get(t, a)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	var body struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	want := []string{"never-loaded", "disabled", "never-loaded"}
	if len(body.Items) != len(want) {
		t.Fatalf("items = %v, want %d", body.Items, len(want))
	}
	for i, w := range want {
		it := body.Items[i]
		if it["status"] != w {
			t.Errorf("item %d status = %v, want %s", i, it["status"], w)
		}
		for _, f := range []string{"lastSuccessAt", "lastAttemptAt", "lastError", "upstreamVersion"} {
			if it[f] != nil {
				t.Errorf("item %d has %s = %v", i, f, it[f])
			}
		}
	}
}

func publishedItem(source string, published func() (bool, error)) status.Item {
	return status.Item{Source: source, Enabled: true, Published: func(context.Context) (bool, error) { return published() }}
}

func listItem(t *testing.T, item status.Item, rec *status.Record) map[string]any {
	t.Helper()
	got, _ := listItemLogged(t, item, rec)
	return got
}

// listItemLogged is listItem that also returns what the endpoint logged.
func listItemLogged(t *testing.T, item status.Item, rec *status.Record) (map[string]any, string) {
	t.Helper()
	var recs []status.Record
	if rec != nil {
		recs = append(recs, *rec)
	}
	var logs bytes.Buffer
	e := endpoint([]status.Item{item}, func(context.Context) ([]status.Record, error) { return recs, nil })
	e.Logger = slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	resp := get(t, newAPI(t, e))
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", resp.Code, resp.Body)
	}
	var body struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil || len(body.Items) != 1 {
		t.Fatalf("body = %s, %v", resp.Body, err)
	}
	return body.Items[0], logs.String()
}

// A source whose status is on file but whose data is not published reports
// unavailable, whatever the record says.
func TestDeriveMovedSource(t *testing.T) {
	rec := &status.Record{Source: "msrc", LastAttemptAt: now, LastSuccessAt: now}
	calls := 0
	item := publishedItem("msrc", func() (bool, error) { calls++; return false, nil })
	if got := status.Derive(t.Context(), item, rec, week, now); got != status.Unavailable {
		t.Errorf("Derive = %q, want unavailable", got)
	}
	calls = 0
	got := listItem(t, item, rec)
	if got["status"] != "unavailable" {
		t.Errorf("status = %v", got["status"])
	}
	if got["lastError"] != "the data now lives in storage.dir; run vulnfeed ingest msrc" {
		t.Errorf("lastError = %v", got["lastError"])
	}
	if calls != 1 {
		t.Errorf("Published called %d times for one item, want 1", calls)
	}
}

// Final review finding 1: the moved-source text replaces lastError only when
// the record cannot explain the missing data itself. A load that ingest
// recorded as failed in its status file keeps its own error, so a failed
// first ingest of msrc does not tell the operator to run that same ingest.
func TestListUnpublishedLastError(t *testing.T) {
	const moved = "the data now lives in storage.dir; run vulnfeed ingest msrc"
	ownError := status.Record{Source: "msrc", LastAttemptAt: now, LastError: "fetch: 429"}
	for _, tc := range []struct {
		name      string
		rec       status.Record
		published func() (bool, error)
		want      string
		wantLog   string
	}{
		{
			name: "file record with an error keeps it",
			rec:  status.Record{Source: "msrc", LastAttemptAt: now, LastError: "fetch: 429 Too Many Requests"},
			want: "fetch: 429 Too Many Requests",
		},
		{
			name: "file record of a success",
			rec:  status.Record{Source: "msrc", LastAttemptAt: now, LastSuccessAt: now},
			want: moved,
		},
		{
			name:      "file record with an error beats a schema error",
			rec:       ownError,
			published: func() (bool, error) { return false, &status.PublicError{Err: errors.New("schema 1, reads 2")} },
			want:      "fetch: 429",
		},
		{
			// The unreadable cause is still news to the operator, so it is
			// logged even though the body shows the record's own error.
			name:      "file record with an error beats an unreadable file",
			rec:       ownError,
			published: func() (bool, error) { return false, errors.New("open /x: corrupt") },
			want:      "fetch: 429",
			wantLog:   "checking published data failed",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			published := tc.published
			if published == nil {
				published = func() (bool, error) { return false, nil }
			}
			got, logs := listItemLogged(t, publishedItem("msrc", published), &tc.rec)
			if got["status"] != "unavailable" || got["lastError"] != tc.want {
				t.Errorf("item = %v, want unavailable with lastError %q", got, tc.want)
			}
			if tc.wantLog == "" && logs != "" {
				t.Errorf("logged %s, want nothing", logs)
			}
			if tc.wantLog != "" && !strings.Contains(logs, tc.wantLog) {
				t.Errorf("log = %q, want it to contain %q", logs, tc.wantLog)
			}
		})
	}
}

// Final review finding 2: a PublicError's text is the lastError, and it is
// not logged as a fault; the state is unavailable even after a success.
func TestListPublishedPublicError(t *testing.T) {
	const text = "msrc: data schema version 1, this vulnfeed reads 2: run vulnfeed ingest"
	rec := status.Record{Source: "msrc", LastAttemptAt: now, LastSuccessAt: now}
	item := publishedItem("msrc", func() (bool, error) {
		return false, &status.PublicError{Err: errors.New(text)}
	})
	var logs bytes.Buffer
	e := endpoint([]status.Item{item}, func(context.Context) ([]status.Record, error) { return []status.Record{rec}, nil })
	e.Logger = slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	resp := get(t, newAPI(t, e))
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", resp.Code, resp.Body)
	}
	var body struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil || len(body.Items) != 1 {
		t.Fatalf("body = %s, %v", resp.Body, err)
	}
	if got := body.Items[0]; got["status"] != "unavailable" || got["lastError"] != text {
		t.Errorf("item = %v, want unavailable with lastError %q", got, text)
	}
	if logs.Len() != 0 {
		t.Errorf("log = %s, want nothing", logs.String())
	}
}

func TestDeriveMovedSourcePublished(t *testing.T) {
	rec := &status.Record{Source: "msrc", LastAttemptAt: now, LastSuccessAt: now}
	got := listItem(t, publishedItem("msrc", func() (bool, error) { return true, nil }), rec)
	if got["status"] != "ok" || got["lastError"] != nil {
		t.Errorf("item = %v, want ok without an error", got)
	}
}

func TestDeriveMovedSourceNoRecord(t *testing.T) {
	called := false
	item := publishedItem("msrc", func() (bool, error) { called = true; return false, nil })
	if got := status.Derive(t.Context(), item, nil, week, now); got != status.NeverLoaded {
		t.Errorf("Derive = %q, want never-loaded", got)
	}
	got := listItem(t, item, nil)
	if got["status"] != "never-loaded" || got["lastError"] != nil {
		t.Errorf("item = %v, want never-loaded", got)
	}
	if called {
		t.Error("Published was called for an item with no record")
	}
}

func TestListPublishedError(t *testing.T) {
	const cause = "open /var/lib/vulnfeed/msrc/CURRENT: permission denied"
	rec := &status.Record{Source: "msrc", LastAttemptAt: now, LastSuccessAt: now}
	items := []status.Item{publishedItem("msrc", func() (bool, error) { return true, errors.New(cause) })}
	var logs bytes.Buffer
	e := endpoint(items, func(context.Context) ([]status.Record, error) { return []status.Record{*rec}, nil })
	e.Logger = slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	resp := get(t, newAPI(t, e))
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", resp.Code, resp.Body)
	}
	if strings.Contains(resp.Body.String(), "/var/lib") || strings.Contains(resp.Body.String(), "permission denied") {
		t.Errorf("body leaks the error: %s", resp.Body)
	}
	var body struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil || len(body.Items) != 1 {
		t.Fatalf("body = %s, %v", resp.Body, err)
	}
	got := body.Items[0]
	if got["status"] != "unavailable" || got["lastError"] != "the published data cannot be read; see the serve log" {
		t.Errorf("item = %v, want unavailable with the fixed text", got)
	}
	var line map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(logs.Bytes()), &line); err != nil {
		t.Fatalf("log = %q: %v", logs.String(), err)
	}
	if line["level"] != "ERROR" || line["source"] != "msrc" || !strings.Contains(fmt.Sprint(line["error"]), cause) {
		t.Errorf("log line = %v, want an ERROR for msrc with the cause", line)
	}
}
