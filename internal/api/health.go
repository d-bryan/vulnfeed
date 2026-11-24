package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

// HealthStatus is the body of GET /healthz (spec service-health).
type HealthStatus struct {
	Status string `json:"status" enum:"ok" doc:"Always ok while the process runs."`
}

type healthOutput struct {
	Body HealthStatus
}

// registerHealth adds GET /healthz, the liveness half of FR-013. It touches
// no database and no upstream host.
func registerHealth(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "health",
		Method:      http.MethodGet,
		Path:        "/healthz",
		Summary:     "Liveness",
		Description: "Returns 200 while the serve process runs.",
		Tags:        []string{"meta"},
	}, func(context.Context, *struct{}) (*healthOutput, error) {
		return &healthOutput{Body: HealthStatus{Status: "ok"}}, nil
	})
}
