package api

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

// readyTimeout bounds the database check behind /readyz (spec
// service-health; an assumption, no requirement sets a value).
const readyTimeout = 2 * time.Second

// Pinger checks that the database answers. *pgxpool.Pool satisfies it.
type Pinger interface {
	Ping(ctx context.Context) error
}

// ReadyStatus is the body of GET /readyz when the service is ready.
type ReadyStatus struct {
	Status string `json:"status" enum:"ready" doc:"Always ready in a 200 response."`
}

type readyOutput struct {
	Body ReadyStatus
}

// Readiness registers GET /readyz: 200 when p answers within readyTimeout,
// 503 problem+json otherwise (the database half of FR-013; the
// schema-version check comes in phase 4). spec passes a nil Pinger, which
// registers the same operation; a nil Pinger is never ready.
func Readiness(p Pinger) Module {
	return func(api huma.API) {
		huma.Register(api, huma.Operation{
			OperationID: "ready",
			Method:      http.MethodGet,
			Path:        "/readyz",
			Summary:     "Readiness",
			Description: "Returns 200 when the database answers on serve's read-only connection, 503 otherwise.",
			Tags:        []string{"meta"},
			Errors:      []int{http.StatusServiceUnavailable},
		}, func(ctx context.Context, _ *struct{}) (*readyOutput, error) {
			if p == nil {
				return nil, huma.Error503ServiceUnavailable("database is unreachable: no database configured")
			}
			ctx, cancel := context.WithTimeout(ctx, readyTimeout)
			defer cancel()
			// The ping error can name hosts and roles, so it is not returned.
			if err := p.Ping(ctx); err != nil {
				return nil, huma.Error503ServiceUnavailable("database is unreachable")
			}
			return &readyOutput{Body: ReadyStatus{Status: "ready"}}, nil
		})
	}
}
