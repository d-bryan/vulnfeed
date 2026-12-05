package cve

import (
	"bytes"
	"log/slog"
	"net/http"
	"strings"
	"testing"
)

// panicValue is what the poisoned read panics with; it must never reach a
// client.
const panicValue = "a CVE read blew up on a poisoned row"

// panickyStore is a store over one NVD record per ID, matching toolCpe,
// whose detail read panics on bad (ruling F4: the beforeDetail seam).
func panickyStore(t *testing.T, bad string, cveIDs ...string) (*Store, *bytes.Buffer) {
	t.Helper()
	root := t.TempDir()
	recs := make([]any, len(cveIDs))
	for i, id := range cveIDs {
		recs[i] = nvdWith(id, toolCpe)
	}
	publishFeed(t, root, FeedNVD, recs)
	var logs bytes.Buffer
	s := NewStore(root, defaultCVE, slog.New(slog.NewJSONHandler(&logs, nil)))
	t.Cleanup(s.Close)
	s.beforeDetail = func(id string) error {
		if id == bad {
			panic(panicValue)
		}
		return nil
	}
	return s, &logs
}

// checkPanicLogged asserts one ERROR line naming the panic, with a stack.
func checkPanicLogged(t *testing.T, logs *bytes.Buffer) {
	t.Helper()
	line := logs.String()
	if strings.Count(line, `"level":"ERROR"`) != 1 || !strings.Contains(line, panicValue) || !strings.Contains(line, `"stack":"goroutine `) {
		t.Errorf("log %s, want one ERROR line with the panic and its stack", line)
	}
}

// Spec cve-source, "A CVE read that panics fails only its request"
// (bound-serve-database-access design D9): a panic in a batch worker is
// returned as an error naming it, logged once at ERROR with its stack, and
// the process lives.
func TestBatchRecoversWorkerPanic(t *testing.T) {
	s, logs := panickyStore(t, "CVE-2024-0002", "CVE-2024-0001", "CVE-2024-0002", "CVE-2024-0003")
	_, err := s.Batch(t.Context(), []string{"CVE-2024-0001", "CVE-2024-0002", "CVE-2024-0003"})
	if err == nil || !strings.Contains(err.Error(), "panicked") || !strings.Contains(err.Error(), panicValue) {
		t.Fatalf("Batch over a panicking read = %v, want an error naming the panic", err)
	}
	checkPanicLogged(t, logs)
}

// The same for the by-CPE detail reads, which fan out the same way.
func TestCpePageRecoversWorkerPanic(t *testing.T) {
	s, logs := panickyStore(t, "CVE-2024-0002", "CVE-2024-0001", "CVE-2024-0002")
	_, err := s.CpePage(t.Context(), toolCpe, pickFirst)
	if err == nil || !strings.Contains(err.Error(), "panicked") || !strings.Contains(err.Error(), panicValue) {
		t.Fatalf("CpePage over a panicking read = %v, want an error naming the panic", err)
	}
	checkPanicLogged(t, logs)
}

// Through the API: getCvesBatch answers a 500 problem whose body hides the
// panic, and a following getCve is answered normally.
func TestBatchPanicIsA500(t *testing.T) {
	s, _ := panickyStore(t, "CVE-2024-0002", "CVE-2024-0001", "CVE-2024-0002", "CVE-2024-3400")
	a := cveAPI(t, s)
	rec := serve(t, a, http.MethodPost, "/v1/cves/batch", `{"cveIds":["CVE-2024-0001","CVE-2024-0002"]}`)
	if rec.Code != http.StatusInternalServerError || !isProblem(rec) {
		t.Fatalf("getCvesBatch over a panicking read = %d %s, want a 500 problem", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), panicValue) || strings.Contains(rec.Body.String(), "panicked") {
		t.Errorf("500 body reveals the panic: %s", rec.Body)
	}
	if rec := serve(t, a, http.MethodGet, "/v1/cves/CVE-2024-3400", ""); rec.Code != http.StatusOK {
		t.Errorf("getCve after the panic = %d %s, want 200", rec.Code, rec.Body)
	}
}
