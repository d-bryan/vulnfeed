package cve

import (
	"context"
	"fmt"
)

// loadFeed loads one feed. The load sequence and the eight feed steps are
// tasks 5.1 and 5.2 (design D3); until then every load fails, so a run
// records the feed unavailable instead of claiming a load.
func loadFeed(_ context.Context, _ string, feed string) error {
	return fmt.Errorf("cve feed %q: loading is not implemented yet", feed)
}
