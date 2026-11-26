package cve

import (
	"bytes"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	cvedb "github.com/vulsio/go-cve-dictionary/db"
	"github.com/vulsio/go-cve-dictionary/models"
)

// panicValue is what panickyDriver panics with; it must never reach a client.
const panicValue = "upstream read blew up on a poisoned row"

// panickyDriver answers one NVD record per ID, and panics on bad.
type panickyDriver struct {
	cvedb.DB
	bad string
}

func (d *panickyDriver) Get(id string) (*models.CveDetail, error) {
	if id == d.bad {
		panic(panicValue)
	}
	return &models.CveDetail{CveID: id, Nvds: []models.Nvd{{CveID: id}}}, nil
}

func (d *panickyDriver) CloseDB() error { return nil }

func panickyStore(t *testing.T, bad string) (*Store, *bytes.Buffer) {
	t.Helper()
	var logs bytes.Buffer
	drv := &panickyDriver{bad: bad}
	s := newStore("postgres://vulnfeed_serve@127.0.0.1:1/vulnfeed?search_path=cve", defaultCVE,
		slog.New(slog.NewJSONHandler(&logs, nil)), func(string) (cvedb.DB, error) { return drv, nil })
	t.Cleanup(s.Close)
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
	s, logs := panickyStore(t, "CVE-2024-0002")
	_, err := s.Batch(t.Context(), []string{"CVE-2024-0001", "CVE-2024-0002", "CVE-2024-0003"})
	if err == nil || !strings.Contains(err.Error(), "panicked") || !strings.Contains(err.Error(), panicValue) {
		t.Fatalf("Batch over a panicking read = %v, want an error naming the panic", err)
	}
	checkPanicLogged(t, logs)
}

// The same for the by-CPE reads, which fan out through eachMatch.
func TestCpeDetailsRecoversWorkerPanic(t *testing.T) {
	s, logs := panickyStore(t, "CVE-2024-0002")
	_, err := s.CpeDetails(t.Context(), "cpe:2.3:a:acme:widget:1.0:*:*:*:*:*:*:*", []string{"CVE-2024-0001", "CVE-2024-0002"})
	if err == nil || !strings.Contains(err.Error(), "panicked") || !strings.Contains(err.Error(), panicValue) {
		t.Fatalf("CpeDetails over a panicking read = %v, want an error naming the panic", err)
	}
	checkPanicLogged(t, logs)
}

// Through the API: getCvesBatch answers a 500 problem whose body hides the
// panic, and a following getCve is answered normally.
func TestBatchPanicIsA500(t *testing.T) {
	s, _ := panickyStore(t, "CVE-2024-0002")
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
