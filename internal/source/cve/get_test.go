package cve

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	cvedb "github.com/vulsio/go-cve-dictionary/db"
	"github.com/vulsio/go-cve-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/config"
)

// fakeDB answers Get from a map, as upstream does: an unknown ID gives an
// empty detail, not an error. Other db.DB methods are not used by the read
// path and panic through the nil embedded interface.
type fakeDB struct {
	cvedb.DB
	details map[string]models.CveDetail
	errs    map[string]error

	mu           sync.Mutex
	active, peak int
	calls        atomic.Int64
	onGet        func()
}

func (f *fakeDB) Get(id string) (*models.CveDetail, error) {
	f.calls.Add(1)
	f.mu.Lock()
	f.active++
	f.peak = max(f.peak, f.active)
	f.mu.Unlock()
	defer func() {
		f.mu.Lock()
		f.active--
		f.mu.Unlock()
	}()
	if f.onGet != nil {
		f.onGet()
	}
	if err := f.errs[id]; err != nil {
		return nil, err
	}
	d := f.details[id]
	d.CveID = id
	return &d, nil
}

// storeWith returns a store over db with the given feed switches.
func storeWith(db cvedb.DB, feeds config.CVESource) *Store {
	return newStore("unused", feeds, slogDiscard(), func(string) (cvedb.DB, error) { return db, nil })
}

func slogDiscard() *slog.Logger { return slog.New(slog.DiscardHandler) }

// Spec cve-source, "Disabled CVE feeds look empty": scenario "Disabled feed
// with old rows" (design D6).
func TestGetMasksDisabled(t *testing.T) {
	db := &fakeDB{details: map[string]models.CveDetail{
		"CVE-2024-20353": {Nvds: []models.Nvd{fxNvd}, Ciscos: []models.Cisco{fxCisco}},
	}}
	feeds := defaultCVE
	feeds.Cisco = false
	got, found, err := storeWith(db, feeds).Get(context.Background(), "CVE-2024-20353")
	if err != nil || !found {
		t.Fatalf("Get = %v, %v; want found", found, err)
	}
	if got.Cisco != nil {
		t.Errorf("cisco = %+v, want empty while disabled", got.Cisco)
	}
	if len(got.Nvd) != 1 {
		t.Errorf("nvd records = %d, want 1", len(got.Nvd))
	}
}

// Spec cve-source, "Disabled CVE feeds look empty": scenario "Only in a
// disabled feed".
func TestGetOnlyDisabledIsUnknown(t *testing.T) {
	db := &fakeDB{details: map[string]models.CveDetail{
		"CVE-2024-20353": {Ciscos: []models.Cisco{fxCisco}},
	}}
	feeds := defaultCVE
	feeds.Cisco = false
	_, found, err := storeWith(db, feeds).Get(context.Background(), "CVE-2024-20353")
	if err != nil || found {
		t.Fatalf("Get = found %v, %v; want not found", found, err)
	}
	// Enabled again, the same rows make it known.
	_, found, err = storeWith(db, defaultCVE).Get(context.Background(), "CVE-2024-20353")
	if err != nil || !found {
		t.Fatalf("Get with cisco enabled = found %v, %v; want found", found, err)
	}
}

// Spec cve-source, "Get a CVE": scenario "Unknown CVE". Upstream returns an
// empty detail for an unknown ID.
func TestGetUnknown(t *testing.T) {
	_, found, err := storeWith(&fakeDB{}, defaultCVE).Get(context.Background(), "CVE-2099-0001")
	if err != nil || found {
		t.Fatalf("Get = found %v, %v; want not found", found, err)
	}
}

// Spec cve-source, "CVE endpoints need the database": scenario "Database
// down" after the driver has opened. A read that fails because PostgreSQL
// cannot be reached reports ErrUnavailable (503), not a read error (500).
func TestGetUnreachableIsUnavailable(t *testing.T) {
	refused := &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connect: connection refused")}
	for name, tc := range map[string]struct {
		err         error
		unavailable bool
	}{
		"network error":            {fmt.Errorf("Failed to fill Nvd. err: %w", refused), true},
		"admin shutdown 57P01":     {&pgconn.PgError{Code: "57P01"}, true},
		"connection failure 08006": {&pgconn.PgError{Code: "08006"}, true},
		"unexpected EOF":           {fmt.Errorf("read: %w", io.ErrUnexpectedEOF), true},
		"bad connection":           {fmt.Errorf("query: %w", driver.ErrBadConn), true},
		"syntax error 42601":       {&pgconn.PgError{Code: "42601"}, false},
		"plain error":              {errors.New("boom"), false},
	} {
		db := &fakeDB{errs: map[string]error{"CVE-2024-0001": tc.err}}
		_, _, err := storeWith(db, defaultCVE).Get(context.Background(), "CVE-2024-0001")
		if got := errors.Is(err, ErrUnavailable); got != tc.unavailable {
			t.Errorf("%s: errors.Is(err, ErrUnavailable) = %v, want %v (err %v)", name, got, tc.unavailable, err)
		}
	}
}

// jvn is disabled by default: its rows are masked like any disabled feed.
func TestGetMasksJvnByDefault(t *testing.T) {
	db := &fakeDB{details: map[string]models.CveDetail{
		"CVE-2024-3400": {Nvds: []models.Nvd{fxNvd}, Jvns: []models.Jvn{fxJvn}},
	}}
	got, found, err := storeWith(db, defaultCVE).Get(context.Background(), "CVE-2024-3400")
	if err != nil || !found || got.Jvn != nil {
		t.Fatalf("Get = %+v, %v, %v; want found with jvn empty", got.Jvn, found, err)
	}
}
