package api

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Spec api-contract, "Requests for unknown host names are refused".
func TestCheckHost(t *testing.T) {
	tests := []struct {
		host    string
		allowed []string
		ok      bool
	}{
		{"localhost:8080", nil, true},
		{"LOCALHOST", nil, true},
		{"127.0.0.1:8080", nil, true},
		{"[::1]:8080", nil, true},
		{"[::1]", nil, true},
		{"192.0.2.10:8080", nil, true},
		{"[fe80::1%25en0]:8080", nil, true},
		{"vulnfeed.lan:8080", []string{"vulnfeed.lan"}, true},
		{"VulnFeed.LAN", []string{"vulnfeed.lan"}, true},
		{"vulnfeed.lan", []string{"VULNFEED.lan"}, true},
		{"attacker.example:8080", nil, false},
		{"localhost.attacker.example", nil, false},
		{"", nil, false},
		{"vulnfeed.lan", nil, false},
		{"vulnfeed.lan.attacker.example", []string{"vulnfeed.lan"}, false},
		{"attacker.example", []string{"vulnfeed.lan"}, false},
		{"user@localhost", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.host, func(t *testing.T) {
			var calls int
			inner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls++
				w.WriteHeader(http.StatusOK)
			})
			var logs bytes.Buffer
			h := CheckHost(inner, tt.allowed, slog.New(slog.NewJSONHandler(&logs, nil)))

			req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
			req.Host = tt.host
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if tt.ok {
				if rec.Code != http.StatusOK || calls != 1 {
					t.Errorf("Host %q: status %d, inner called %d times, want 200 and 1", tt.host, rec.Code, calls)
				}
				if logs.Len() != 0 {
					t.Errorf("Host %q: accepted request logged:\n%s", tt.host, logs.String())
				}
				return
			}
			assertProblem(t, rec, http.StatusMisdirectedRequest)
			if calls != 0 {
				t.Errorf("Host %q: inner handler called %d times, want 0", tt.host, calls)
			}
			if !strings.Contains(rec.Body.String(), "server.allowed_hosts") {
				t.Errorf("Host %q: detail does not name server.allowed_hosts: %s", tt.host, rec.Body.String())
			}
			lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
			if len(lines) != 1 {
				t.Fatalf("Host %q: %d log lines, want 1:\n%s", tt.host, len(lines), logs.String())
			}
			var line map[string]any
			if err := json.Unmarshal([]byte(lines[0]), &line); err != nil {
				t.Fatal(err)
			}
			if line["level"] != "INFO" || line["host"] != tt.host {
				t.Errorf("Host %q: log line = %v, want INFO naming the host", tt.host, line)
			}
		})
	}
}

// A refused host that is very long is cut in the detail and the log.
func TestCheckHostTruncatesLongHost(t *testing.T) {
	var logs bytes.Buffer
	h := CheckHost(http.NotFoundHandler(), nil, slog.New(slog.NewJSONHandler(&logs, nil)))
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Host = strings.Repeat("a", 5000)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	assertProblem(t, rec, http.StatusMisdirectedRequest)
	if rec.Body.Len() > 1000 || logs.Len() > 1000 {
		t.Errorf("detail is %d bytes and log %d bytes, want both cut short", rec.Body.Len(), logs.Len())
	}
}
