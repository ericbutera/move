// Package application wires the process lifecycle and dependency adapters.
package application

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"path/filepath"

	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/core/observability"
	"github.com/ericbutera/move/internal/core/temporal"
	"github.com/ericbutera/move/internal/maps"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/admin"
	"github.com/ericbutera/move/internal/storage/bucket"
	"github.com/ericbutera/move/internal/storage/database"
	"github.com/ericbutera/move/internal/storage/fitness"
	"github.com/ericbutera/move/internal/storage/heatmaps"
	"github.com/ericbutera/move/internal/storage/mapimages"
	reportstorage "github.com/ericbutera/move/internal/storage/reports"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	"github.com/ericbutera/move/internal/storage/users"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/ericbutera/move/internal/workflowclient"
	"github.com/ericbutera/move/internal/workflowhistory"
	"github.com/samber/lo"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func Run(ctx context.Context, settings config.Config, logger *slog.Logger) (result error) {
	shutdownTracing := observability.InitTracing(
		ctx, settings.ServiceName, settings.Version, settings.Environment,
	)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), settings.ShutdownTimeout)
		defer cancel()

		result = errors.Join(result, shutdownTracing(shutdownCtx))
	}()

	metrics, stopMetrics := observability.InitMetrics("api")
	defer func() { result = errors.Join(result, stopMetrics(context.WithoutCancel(ctx))) }()

	http.DefaultTransport = otelhttp.NewTransport(http.DefaultTransport)
	startupCtx, cancel := context.WithTimeout(ctx, settings.StartupTimeout)

	connection := database.Open(startupCtx, settings.DatabaseURL)

	cancel()

	defer func() { result = errors.Join(result, connection.Close()) }()

	verifier := auth.NewTokenVerifier(ctx, auth.TokenConfig{
		IssuerURL: settings.OIDCIssuerURL, Audience: settings.OIDCAudience,
		RequiredScope: settings.OIDCRequiredScope, Timeout: settings.RequestTimeout,
	})
	authentication := auth.NewService(verifier, users.NewRepository(connection.Client))

	temporalConnection := temporal.Connect(ctx, settings, logger)
	defer temporalConnection.Close()

	uploadService, closeUploads := startUploads(ctx, settings, logger, connection.Client, temporalConnection)
	defer closeUploads()

	transfers := lo.Must(uploads.NewResumable(filepath.Join(settings.UploadDirectory, "tus"),
		"/api"+uploads.ArchiveUploadPath+"/", uploadService))

	originals := lo.Must(bucket.OpenLocal(settings.UploadDirectory))
	defer func() { result = errors.Join(result, originals.Close()) }()

	strava := startStrava(ctx, settings, logger, connection.Client)
	defer strava.close()

	renderer := lo.Must(maps.New(settings.MapRendererAddress, settings.MapServiceToken))
	defer func() { result = errors.Join(result, renderer.Close()) }()

	starter := workflowclient.New(temporalConnection).WithWorkflowMetadata(settings.TemporalWorkflowSearchAttributes)
	segmentJobs := workflowclient.NewSegments(temporalConnection).WithWorkflowMetadata(settings.TemporalWorkflowSearchAttributes)
	segmentRepository := segments.New(connection.Client)
	segmentService := services.NewSegments(segmentRepository, originals, segmentJobs)

	activityRepository := activities.NewRepository(connection.Client)
	metrics.RegisterActivityCounts(activityRepository)
	handler := api.NewServer(api.Options{
		WorkflowRuns: services.NewWorkflowRuns(workflowhistory.New(temporalConnection, workflowhistory.Settings{
			Namespace: settings.TemporalNamespace, UIURL: settings.TemporalUIURL, Indexed: settings.TemporalWorkflowSearchAttributes,
		}), admin.NewRepository(connection.Client, settings.StravaAuthorization.AppID), settings.TemporalWorkflowSearchAttributes),
		Admin: services.NewAdmin(admin.NewRepository(connection.Client, settings.StravaAuthorization.AppID),
			services.NewActivityJobs(activityRepository, starter), strava.Service, starter),
		AdminSegments:     services.NewAdminSegments(admin.NewRepository(connection.Client, settings.StravaAuthorization.AppID), segmentRepository, segmentService, segmentJobs),
		UserReprocess:     services.NewUserReprocess(activityRepository, starter),
		Preferences:       services.NewPreferences(users.NewRepository(connection.Client)),
		HeartRateProfiles: services.NewHeartRateProfiles(users.NewRepository(connection.Client)),
		Maps: services.NewMaps(heatmaps.New(connection.Client),
			mapimages.New(connection.Client, renderer), starter),
		SegmentViews:     services.NewSegmentViews(segmentviews.New(connection.Client)),
		Strava:           strava.Service,
		Fitness:          services.NewFitness(fitness.New(connection.Client), starter),
		Reports:          services.NewReports(reportstorage.New(connection.Client)),
		ActivityJobs:     services.NewActivityJobs(activityRepository, starter),
		Uploads:          uploadService,
		Archives:         uploadService,
		ArchiveTransfers: transfers,
		Activities:       services.NewActivities(activityRepository),
		Segments:         segmentService,
		Auth:             authentication,
		AllowedOrigins:   settings.CORSAllowedOrigins, ServiceName: settings.ServiceName, Version: settings.Version,
		Readiness: connection.SQLDB.PingContext, Logger: logger, Metrics: metrics,
	})
	server := &http.Server{
		Addr: settings.APIAddr, Handler: handler,
		ReadHeaderTimeout: settings.RequestTimeout, ReadTimeout: settings.RequestTimeout,
		WriteTimeout: settings.RequestTimeout, IdleTimeout: settings.RequestTimeout,
	}

	defer func() { result = errors.Join(result, server.Close()) }()

	stopped := make(chan error, 1)
	go func() { stopped <- server.ListenAndServe() }()

	logger.Info("API started", "address", settings.APIAddr)

	select {
	case err := <-strava.Stopped:
		return err
	case err := <-stopped:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve API: %w", err)
		}

		return nil
	case <-ctx.Done():
		shutdownCtx, shutdownCancel := context.WithTimeout(context.WithoutCancel(ctx), settings.ShutdownTimeout)
		defer shutdownCancel()

		return server.Shutdown(shutdownCtx)
	}
}
