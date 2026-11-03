package ingestion

import (
	"context"
	"errors"
	"log/slog"

	"github.com/ericbutera/move/internal/archive"
	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/core/observability"
	"github.com/ericbutera/move/internal/core/temporal"
	"github.com/ericbutera/move/internal/location"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/bucket"
	"github.com/ericbutera/move/internal/storage/database"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/uploadhistory"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/samber/lo"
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

	connection := temporal.Connect(ctx, settings, logger)
	defer connection.Close()

	objects := lo.Must(bucket.OpenLocal(settings.UploadDirectory))
	defer func() { result = errors.Join(result, objects.Close()) }()

	archives := archive.New(objects, settings.ArchiveDirectory)
	if settings.ArchiveWorker {
		runner := worker.New(connection, workflows.ArchiveTaskQueue,
			worker.Options{WorkerStopTimeout: settings.ShutdownTimeout, MaxConcurrentActivityExecutionSize: 2})
		steps := &Activities{Archives: archives}
		runner.RegisterActivityWithOptions(steps.PrepareArchive, sdkactivity.RegisterOptions{Name: workflows.PrepareArchive})
		runner.RegisterActivityWithOptions(steps.CleanupArchive, sdkactivity.RegisterOptions{Name: workflows.CleanupArchive})

		return runWorker(ctx, logger, runner, workflows.ArchiveTaskQueue)
	}

	connectionDB := database.Open(ctx, settings.DatabaseURL)
	defer func() { result = errors.Join(result, connectionDB.Close()) }()

	runner := worker.New(connection, workflows.TaskQueue, worker.Options{WorkerStopTimeout: settings.ShutdownTimeout})

	register(runner,
		&Activities{
			Segments:   segments.New(connectionDB.Client),
			Uploads:    uploadhistory.New(connectionDB.Client),
			Archives:   archives,
			Objects:    objects,
			Recordings: recordings.New(connectionDB.Client),
			Summaries:  activities.NewRepository(connectionDB.Client),
			Geocoder:   location.NewGeocoder(),
		})

	return runWorker(ctx, logger, runner, workflows.TaskQueue)
}

func runWorker(ctx context.Context, logger *slog.Logger, runner worker.Worker, queue string) error {
	lo.Must0(runner.Start())
	defer runner.Stop()

	logger.Info("Activity ingestion worker started", "task_queue", queue)

	<-ctx.Done()

	return nil
}
