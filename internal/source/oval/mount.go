package oval

import (
	"log/slog"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/config"
)

// Mount builds the store serve reads the oval schema through, from serveDSN
// and the sources.oval snapshot, and this module's operations over it; Close
// releases the store (lift-shared-module-code design D6). It opens nothing:
// the store connects on the first request that needs it.
func Mount(serveDSN string, cfg config.OVALSource, logger *slog.Logger) (api.Mount, error) {
	s, err := NewStore(serveDSN, cfg, logger)
	if err != nil {
		return api.Mount{}, err
	}
	return api.Mount{Module: Register(s, logger), Close: s.Close}, nil
}
