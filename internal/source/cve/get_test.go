package cve

import (
	"context"
	"testing"

	"github.com/vulsio/go-cve-dictionary/models"
)

// nvdOf is fxNvd as the record of cveID.
func nvdOf(cveID string) models.Nvd {
	n := parityCopy(fxNvd)
	n.CveID = cveID
	return n
}

// Spec cve-source, "Disabled CVE feeds look empty": scenario "Disabled feed
// with old rows" (design D6), and the store's masking ported onto files:
// cisco's generation stays published, unread.
func TestGetMasksDisabled(t *testing.T) {
	root := t.TempDir()
	publishFeed(t, root, FeedNVD, []any{nvdOf(fxCisco.CveID)})
	publishFeed(t, root, FeedCisco, []any{fxCisco})
	feeds := defaultCVE
	feeds.Cisco = false
	got, found, err := newTestStore(t, root, feeds).Get(context.Background(), fxCisco.CveID)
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
	root := t.TempDir()
	publishFeed(t, root, FeedCisco, []any{fxCisco})
	feeds := defaultCVE
	feeds.Cisco = false
	_, found, err := newTestStore(t, root, feeds).Get(context.Background(), fxCisco.CveID)
	if err != nil || found {
		t.Fatalf("Get = found %v, %v; want not found", found, err)
	}
	// Enabled again, the same file makes it known.
	_, found, err = newTestStore(t, root, defaultCVE).Get(context.Background(), fxCisco.CveID)
	if err != nil || !found {
		t.Fatalf("Get with cisco enabled = found %v, %v; want found", found, err)
	}
}

// Spec cve-source, "Get a CVE": scenario "Unknown CVE", with every feed
// published.
func TestGetUnknown(t *testing.T) {
	root := t.TempDir()
	publishFeed(t, root, FeedNVD, []any{nvdOf("CVE-2024-3400")})
	publishFeed(t, root, FeedCisco, []any{fxCisco})
	_, found, err := newTestStore(t, root, defaultCVE).Get(context.Background(), "CVE-2099-0001")
	if err != nil || found {
		t.Fatalf("Get = found %v, %v; want not found", found, err)
	}
}

// jvn is disabled by default: its file is not read, like any disabled
// feed's.
func TestGetMasksJvnByDefault(t *testing.T) {
	root := t.TempDir()
	publishFeed(t, root, FeedNVD, []any{nvdOf(fxJvn.CveID)})
	publishFeed(t, root, FeedJVN, []any{fxJvn})
	got, found, err := newTestStore(t, root, defaultCVE).Get(context.Background(), fxJvn.CveID)
	if err != nil || !found || got.Jvn != nil {
		t.Fatalf("Get = %+v, %v, %v; want found with jvn empty", got.Jvn, found, err)
	}
}
