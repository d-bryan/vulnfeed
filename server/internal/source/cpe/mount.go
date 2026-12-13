package cpe

import (
	"log/slog"

	"github.com/d-bryan/vulnfeed/server/internal/api"
	"github.com/d-bryan/vulnfeed/server/internal/config"
)

// Mount builds the store serve reads cpe's published generations under
// storageDir through, from the sources.cpe snapshot, and this module's
// operations over it; Close releases the store and Ready tells /readyz when
// an enabled feed's published generation cannot be read
// (lift-shared-module-code design D6). It opens nothing: the store opens a
// generation on the first request that needs it. The error is always nil;
// the signature matches the other modules' Mount, which can fail on a bad
// DSN.
func Mount(storageDir string, cfg config.CPESource, logger *slog.Logger) (api.Mount, error) {
	s := NewStore(storageDir, cfg, logger)
	return api.Mount{Module: Register(s, logger), Close: s.Close, Ready: s.Ready}, nil
}
