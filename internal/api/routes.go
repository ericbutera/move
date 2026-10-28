package api

import (
	"github.com/ericbutera/move/internal/core/observability"
	"github.com/labstack/echo/v5"
)

const (
	apiPrefix      = "/api"
	healthRoute    = "/health"
	readinessRoute = "/ready"
	versionRoute   = "/version"
	metricsRoute   = "/metrics"
)

func registerRoutes(server *echo.Echo, handler *systemHandler, metrics *observability.PrometheusRegistry) {
	group := server.Group(apiPrefix)
	group.GET(healthRoute, handler.health)
	group.GET(readinessRoute, handler.ready)
	group.GET(versionRoute, handler.version)
	server.GET(metricsRoute, echo.WrapHandler(metrics.Handler()))
}
