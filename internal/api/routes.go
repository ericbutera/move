package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

const (
	apiPrefix      = "/api"
	healthRoute    = "/health"
	readinessRoute = "/ready"
	versionRoute   = "/version"
	metricsRoute   = "/metrics"
)

func registerRoutes(contract huma.API, handler *systemHandler) {
	huma.Register(contract, huma.Operation{
		OperationID: "getHealth", Method: http.MethodGet, Path: healthRoute,
		Summary: "Read process liveness", Tags: []string{"System"}, Errors: []int{http.StatusInternalServerError},
	}, handler.health)
	huma.Register(contract, huma.Operation{
		OperationID: "getReadiness", Method: http.MethodGet, Path: readinessRoute,
		Summary: "Read database readiness", Tags: []string{"System"}, Errors: []int{http.StatusServiceUnavailable},
	}, handler.ready)
	huma.Register(contract, huma.Operation{
		OperationID: "getVersion", Method: http.MethodGet, Path: versionRoute,
		Summary: "Read service build identity", Tags: []string{"System"}, Errors: []int{http.StatusInternalServerError},
	}, handler.version)
}
