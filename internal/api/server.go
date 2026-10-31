// Package api adapts application services to Huma operations over Echo HTTP routes.
package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/ericbutera/move/internal/api/handlers"
	stravahandlers "github.com/ericbutera/move/internal/api/handlers/account/strava"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/core/observability"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

const (
	apiMetricsComponent = "api"
	metricsRoute        = "/metrics"
)

type Options struct {
	Strava         stravahandlers.Service
	Uploads        handlers.UploadService
	Activities     handlers.ActivityService
	Auth           *auth.Service
	AllowedOrigins []string
	ServiceName    string
	Version        string
	Readiness      func(context.Context) error
	Logger         *slog.Logger
	Metrics        *observability.PrometheusRegistry
}

func NewServer(options Options) *echo.Echo {
	if options.Metrics == nil {
		options.Metrics = observability.NewPrometheusRegistry(apiMetricsComponent)
	}

	server := echo.NewWithConfig(echo.Config{Logger: options.Logger, HTTPErrorHandler: handlers.Problem})
	server.Use(middleware.Recover())

	if len(options.AllowedOrigins) > 0 {
		server.Use(middleware.CORSWithConfig(middleware.CORSConfig{
			AllowOrigins: options.AllowedOrigins,
			AllowHeaders: []string{
				"Authorization", "Content-Type", "Tus-Resumable", "Upload-Length", "Upload-Offset", "Upload-Metadata",
			},
			ExposeHeaders: []string{
				"Location", "Tus-Resumable", "Upload-Offset", "Upload-Length", "Tus-Version", "Tus-Extension", "Tus-Max-Size",
			},
			AllowMethods: []string{
				http.MethodGet, http.MethodPost, http.MethodDelete, http.MethodPatch, http.MethodHead, http.MethodOptions,
			},
		}))
	}

	server.Use(observabilityMiddleware(options.Logger, options.Metrics))
	registerAPI(server, options)
	server.GET(metricsRoute, echo.WrapHandler(options.Metrics.Handler()))

	return server
}
