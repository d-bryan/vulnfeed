package cve

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func ids(details []CveDetail) []string {
	out := make([]string, len(details))
	for i, d := range details {
		out[i] = d.CveID
	}
	return out
}

// nvdStore publishes one NVD record for each of cveIDs and returns a store
// over them with the default switches.
func nvdStore(t *testing.T, cveIDs ...string) *Store {
	t.Helper()
	root := t.TempDir()
	recs := make([]any, len(cveIDs))
	for i, id := range cveIDs {
		recs[i] = nvdWith(id, toolCpe)
	}
	publishFeed(t, root, FeedNVD, recs)
	return newTestStore(t, root, defaultCVE)
}

// Spec cve-source, "Get CVEs in a batch": scenario "Order and omission",
// with the spec's own IDs.
func TestBatchOrderDedupOmit(t *testing.T) {
	s := nvdStore(t, "CVE-2024-0001", "CVE-2024-0002")
	var calls atomic.Int64
	s.beforeDetail = func(string) error { calls.Add(1); return nil }
	got, err := s.Batch(context.Background(),
		[]string{"CVE-2024-0002", "CVE-2099-0001", "CVE-2024-0001", "CVE-2024-0002"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"CVE-2024-0002", "CVE-2024-0001"}; !slices.Equal(ids(got), want) {
		t.Errorf("batch = %v, want %v", ids(got), want)
	}
	if n := calls.Load(); n != 3 {
		t.Errorf("details read %d times, want 3 (the repeat is read once)", n)
	}
}

// Spec cve-source, "Get CVEs in a batch": scenario "Nothing known".
func TestBatchNothingKnown(t *testing.T) {
	got, err := nvdStore(t, "CVE-2024-0001").Batch(context.Background(), []string{"CVE-2099-0001", "CVE-2099-0002"})
	if err != nil || len(got) != 0 {
		t.Fatalf("batch = %v, %v; want empty", got, err)
	}
}

// Design D7: 50 IDs are read concurrently, never more than 8 at once
// (ruling F4: the bound is held through the beforeDetail seam).
func TestBatchConcurrencyLimit(t *testing.T) {
	var in []string
	for i := range 50 {
		in = append(in, fmt.Sprintf("CVE-2024-%04d", i+1))
	}
	s := nvdStore(t, in...)
	var mu sync.Mutex
	active, peak := 0, 0
	s.beforeDetail = func(string) error {
		mu.Lock()
		active++
		peak = max(peak, active)
		mu.Unlock()
		time.Sleep(5 * time.Millisecond)
		mu.Lock()
		active--
		mu.Unlock()
		return nil
	}
	got, err := s.Batch(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(ids(got), in) {
		t.Errorf("batch order differs from the request")
	}
	if peak > batchConcurrency {
		t.Errorf("peak concurrent reads = %d, want at most %d", peak, batchConcurrency)
	}
	if peak < 2 {
		t.Errorf("peak concurrent reads = %d, want concurrency", peak)
	}
}

// Design D7: a read error fails the batch.
func TestBatchErrorFails(t *testing.T) {
	s := nvdStore(t, "CVE-2024-0001", "CVE-2024-0002")
	boom := errors.New("read failed")
	s.beforeDetail = func(id string) error {
		if id == "CVE-2024-0002" {
			return boom
		}
		return nil
	}
	if _, err := s.Batch(context.Background(), []string{"CVE-2024-0001", "CVE-2024-0002"}); !errors.Is(err, boom) {
		t.Fatalf("batch with a failing read = %v, want its error", err)
	}
}

// Spec cve-source, "CVE endpoints need the database": a batch while an
// enabled feed's generation cannot be read reports ErrUnavailable.
func TestBatchUnavailable(t *testing.T) {
	root := t.TempDir()
	publishSchema(t, root, FeedNVD, storeSchemaVersion+1)
	if _, err := newTestStore(t, root, defaultCVE).Batch(context.Background(), []string{"CVE-2024-0001"}); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
}
