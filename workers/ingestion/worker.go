package ingestion

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/ericbutera/move/internal/archive"
	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/core/observability"
	"github.com/ericbutera/move/internal/core/temporal"
	"github.com/ericbutera/move/internal/location"
	"github.com/ericbutera/move/internal/maps"
	"github.com/ericbutera/move/internal/scheduler"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/bucket"
	"github.com/ericbutera/move/internal/storage/database"
	"github.com/ericbutera/move/internal/storage/fitness"
	"github.com/ericbutera/move/internal/storage/heatmaps"
	"github.com/ericbutera/move/internal/storage/mapimages"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	"github.com/ericbutera/move/internal/storage/uploadhistory"
	fitnessworker "github.com/ericbutera/move/workers/fitness"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/samber/lo"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	sdkactivity "go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/worker"
)

// Run connects Temporal and runs the worker for all ingestion entry workflows and shared steps.
func Run(ctx context.Context, settings config.Config, logger *slog.Logger) (result error) {
	shutdown := observability.InitTracing(ctx, settings.ServiceName, settings.Version, settings.Environment)
	defer func() {
		stop, cancel := context.WithTimeout(context.WithoutCancel(ctx), settings.ShutdownTimeout)
		defer cancel()

		result = errors.Join(result, shutdown(stop))
	}()

	metrics, stopMetrics := observability.InitMetrics("go_worker")
	defer func() { result = errors.Join(result, stopMetrics(context.WithoutCancel(ctx))) }()

	http.DefaultTransport = otelhttp.NewTransport(http.DefaultTransport)

	connection := temporal.Connect(ctx, settings, logger)
	defer connection.Close()

	objects := lo.Must(bucket.OpenLocal(settings.UploadDirectory))
	defer func() { result = errors.Join(result, objects.Close()) }()

	archives := archive.New(objects, settings.ArchiveDirectory)
	if settings.ArchiveWorker {
		options := temporal.WorkerOptions(settings.ShutdownTimeout)
		options.MaxConcurrentActivityExecutionSize = 2
		runner := worker.New(connection, workflows.ArchiveTaskQueue, options)
		steps := &Activities{Archives: archives}
		runner.RegisterActivityWithOptions(steps.PrepareArchive,
			sdkactivity.RegisterOptions{Name: workflows.PrepareArchive})
		runner.RegisterActivityWithOptions(steps.CleanupArchive,
			sdkactivity.RegisterOptions{Name: workflows.CleanupArchive})

		return runWorker(ctx, logger, runner, workflows.ArchiveTaskQueue, metrics, settings.WorkerMetricsAddr)
	}

	connectionDB := database.Open(ctx, settings.DatabaseURL)
	defer func() { result = errors.Join(result, connectionDB.Close()) }()

	renderer := lo.Must(maps.New(settings.MapRendererAddress, settings.MapServiceToken))
	defer func() { result = errors.Join(result, renderer.Close()) }()

	runner := worker.New(connection, workflows.TaskQueue, temporal.WorkerOptions(settings.ShutdownTimeout))

	steps := &Activities{
		ReprocessHistory: activities.NewRepository(connectionDB.Client),
		Readiness:        activities.NewRepository(connectionDB.Client),
		Achievements:     activities.NewRepository(connectionDB.Client),
		Climbs:           activities.NewRepository(connectionDB.Client),
		HeartRateZones:   activities.NewRepository(connectionDB.Client),
		Previews:         mapimages.New(connectionDB.Client, renderer),
		Heatmap:          heatmaps.New(connectionDB.Client),
		SegmentViews:     segmentviews.New(connectionDB.Client),
		Mutations:        activities.NewRepository(connectionDB.Client),
		Replacements:     activities.NewRepository(connectionDB.Client),
		Failures:         activities.NewRepository(connectionDB.Client),
		Segments:         segments.New(connectionDB.Client),
		Uploads:          uploadhistory.New(connectionDB.Client),
		Archives:         archives,
		Objects:          objects,
		Recordings:       recordings.New(connectionDB.Client),
		Summaries:        activities.NewRepository(connectionDB.Client),
		Geocoder:         location.NewGeocoder(),
	}
	register(runner, steps)

	fitnessworker.Register(runner, &fitnessworker.Activities{
		Repository: fitness.New(connectionDB.Client), Sources: activities.NewRepository(connectionDB.Client),
	})

	if err := scheduler.EnsureFitness(ctx, connection.ScheduleClient()); err != nil {
		return err
	}

	closeStrava := registerStrava(ctx, settings, connectionDB.Client, objects, runner, logger)
	defer closeStrava()

	previews := previewWorker(connection, steps, settings.ShutdownTimeout)

	lo.Must0(previews.Start())
	defer previews.Stop()

	return runWorker(ctx, logger, runner, workflows.TaskQueue, metrics, settings.WorkerMetricsAddr)
}

func runWorker(ctx context.Context, logger *slog.Logger, runner worker.Worker, queue string, metrics *observability.PrometheusRegistry, address string) error {
	lo.Must0(runner.Start())
	defer runner.Stop()

	logger.Info("Activity ingestion worker started", "task_queue", queue)

	return observability.ServeMetrics(ctx, address, metrics)
}
