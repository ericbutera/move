package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
)

const (
	HealthRoute    = "/health"
	ReadinessRoute = "/ready"
	VersionRoute   = "/version"
)

func RegisterSystem(contract huma.API, handler *handlers.System) {
	huma.Register(contract, huma.Operation{
		OperationID: "getHealth", Method: http.MethodGet, Path: HealthRoute,
		Summary: "Read process liveness", Tags: []string{"System"}, Errors: []int{http.StatusInternalServerError},
	}, handler.Health)
	huma.Register(contract, huma.Operation{
		OperationID: "getReadiness", Method: http.MethodGet, Path: ReadinessRoute,
		Summary: "Read database readiness", Tags: []string{"System"}, Errors: []int{http.StatusServiceUnavailable},
	}, handler.Ready)
	huma.Register(contract, huma.Operation{
		OperationID: "getVersion", Method: http.MethodGet, Path: VersionRoute,
		Summary: "Read service build identity", Tags: []string{"System"}, Errors: []int{http.StatusInternalServerError},
	}, handler.Version)
}
