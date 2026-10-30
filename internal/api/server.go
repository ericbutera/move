// Package api adapts application services to Echo HTTP routes.
package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/core/observability"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

const apiMetricsComponent = "api"

type Options struct {
	Uploads        UploadService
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

	server := echo.NewWithConfig(echo.Config{
		Logger:           options.Logger,
		HTTPErrorHandler: mapHTTPError,
	})
	server.Use(middleware.Recover())

	if options.Auth != nil {
		registerAuthRoutes(server, options.Auth)

		if options.Uploads != nil {
			registerUploadRoutes(server, options.Uploads, options.Auth)
		}
	}

	if len(options.AllowedOrigins) > 0 {
		server.Use(middleware.CORSWithConfig(middleware.CORSConfig{
			AllowOrigins: options.AllowedOrigins,
			AllowHeaders: []string{
				"Authorization", "Content-Type", "Tus-Resumable", "Upload-Length", "Upload-Offset", "Upload-Metadata",
			},
			ExposeHeaders: []string{
				"Location", "Tus-Resumable", "Upload-Offset", "Upload-Length", "Tus-Version", "Tus-Extension", "Tus-Max-Size",
			},
			AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodHead, http.MethodOptions},
		}))
	}

	server.Use(observabilityMiddleware(options.Logger, options.Metrics))
	registerRoutes(server, newSystemHandler(options), options.Metrics)

	return server
}
