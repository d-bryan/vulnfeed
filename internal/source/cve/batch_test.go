package cve

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	cvedb "github.com/vulsio/go-cve-dictionary/db"
	"github.com/vulsio/go-cve-dictionary/models"
)

func ids(details []CveDetail) []string {
	out := make([]string, len(details))
	for i, d := range details {
		out[i] = d.CveID
	}
	return out
}

// Spec cve-source, "Get CVEs in a batch": scenario "Order and omission",
// with the spec's own IDs.
func TestBatchOrderDedupOmit(t *testing.T) {
	db := &fakeDB{details: map[string]models.CveDetail{
		"CVE-2024-0001": {Nvds: []models.Nvd{fxNvd}},
		"CVE-2024-0002": {Nvds: []models.Nvd{fxNvd}},
	}}
	got, err := storeWith(db, defaultCVE).Batch(context.Background(),
		[]string{"CVE-2024-0002", "CVE-2099-0001", "CVE-2024-0001", "CVE-2024-0002"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"CVE-2024-0002", "CVE-2024-0001"}; !slices.Equal(ids(got), want) {
		t.Errorf("batch = %v, want %v", ids(got), want)
	}
	if n := db.calls.Load(); n != 3 {
		t.Errorf("upstream Get called %d times, want 3 (the repeat is read once)", n)
	}
}

// Spec cve-source, "Get CVEs in a batch": scenario "Nothing known".
func TestBatchNothingKnown(t *testing.T) {
	got, err := storeWith(&fakeDB{}, defaultCVE).Batch(context.Background(), []string{"CVE-2099-0001", "CVE-2099-0002"})
	if err != nil || len(got) != 0 {
		t.Fatalf("batch = %v, %v; want empty", got, err)
	}
}

// Design D7: 50 IDs are read concurrently, never more than 8 at once.
func TestBatchConcurrencyLimit(t *testing.T) {
	db := &fakeDB{details: map[string]models.CveDetail{}, onGet: func() { time.Sleep(5 * time.Millisecond) }}
	var in []string
	for i := range 50 {
		id := fmt.Sprintf("CVE-2024-%04d", i+1)
		in = append(in, id)
		db.details[id] = models.CveDetail{Nvds: []models.Nvd{fxNvd}}
	}
	got, err := storeWith(db, defaultCVE).Batch(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(ids(got), in) {
		t.Errorf("batch order differs from the request")
	}
	if db.peak > batchConcurrency {
		t.Errorf("peak concurrent Gets = %d, want at most %d", db.peak, batchConcurrency)
	}
	if db.peak < 2 {
		t.Errorf("peak concurrent Gets = %d, want concurrency", db.peak)
	}
}

// Design D7: an upstream error other than a missing table fails the batch.
func TestBatchErrorFails(t *testing.T) {
	db := &fakeDB{
		details: map[string]models.CveDetail{"CVE-2024-0001": {Nvds: []models.Nvd{fxNvd}}},
		errs:    map[string]error{"CVE-2024-0002": errors.New("connection reset")},
	}
	if _, err := storeWith(db, defaultCVE).Batch(context.Background(), []string{"CVE-2024-0001", "CVE-2024-0002"}); err == nil {
		t.Fatal("batch with a failing read succeeded")
	}
}

// Spec cve-source, "CVE endpoints need the database": a batch while the
// database is unreachable reports ErrUnavailable.
func TestBatchUnavailable(t *testing.T) {
	s := newStore("unused", defaultCVE, slogDiscard(), func(string) (cvedb.DB, error) {
		return nil, errors.New("connection refused")
	})
	if _, err := s.Batch(context.Background(), []string{"CVE-2024-0001"}); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
}
