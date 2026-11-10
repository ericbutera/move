// Package api adapts application services to Huma operations over Echo HTTP routes.
package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/ericbutera/move/internal/api/handlers"
	account "github.com/ericbutera/move/internal/api/handlers/account/strava"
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
	WorkflowRuns      handlers.WorkflowRunService
	Admin             handlers.AdminService
	AdminSegments     handlers.AdminSegmentService
	UserReprocess     handlers.UserReprocessService
	HeartRateProfiles handlers.HeartRateProfileService
	Preferences       handlers.PreferenceService
	Maps              handlers.MapService
	SegmentViews      handlers.SegmentViewService
	Fitness           handlers.FitnessService
	Reports           handlers.ReportService
	ActivityJobs      handlers.ActivityJobService

	Strava           account.Service
	Uploads          handlers.UploadService
	Archives         handlers.ArchiveService
	ArchiveTransfers handlers.ArchiveTransfers
	Activities       handlers.ActivityService
	Segments         handlers.SegmentService
	Auth             *auth.Service
	AllowedOrigins   []string
	ServiceName      string
	Version          string
	Readiness        func(context.Context) error
	Logger           *slog.Logger
	Metrics          *observability.PrometheusRegistry
}

func NewServer(options Options) *echo.Echo {
	if options.Metrics == nil {
		options.Metrics = observability.NewPrometheusRegistry(apiMetricsComponent)
	}

	server := echo.NewWithConfig(echo.Config{Logger: options.Logger, HTTPErrorHandler: handlers.Problem})
	server.Use(middleware.Recover())

	if len(options.AllowedOrigins) > 0 {
		server.Use(middleware.CORSWithConfig(middleware.CORSConfig{
			AllowOrigins:     options.AllowedOrigins,
			AllowCredentials: true,
			AllowHeaders: []string{
				"Authorization", "Content-Type", "Tus-Resumable", "Upload-Length", "Upload-Offset", "Upload-Metadata",
				"Traceparent", "Tracestate", "Baggage", "X-Request-ID",
			},
			ExposeHeaders: []string{
				"Location", "Upload-Offset", "Upload-Length", "Tus-Resumable", "Tus-Version", "Tus-Max-Size", "Tus-Extension",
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
