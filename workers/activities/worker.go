package activities

import (
	"context"
	"errors"
	"log/slog"

	activitymodel "github.com/ericbutera/move/internal/activities"
	activityfiles "github.com/ericbutera/move/internal/activities/files"
	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/core/observability"
	"github.com/ericbutera/move/internal/core/temporal"
	storage "github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/database"
	"github.com/ericbutera/move/internal/storage/objects"
	"github.com/samber/lo"
	"go.temporal.io/sdk/worker"
)

// Run connects storage and Temporal, registers UploadActivity and ProcessActivity,
// and runs their worker until shutdown.
func Run(ctx context.Context, settings config.Config, logger *slog.Logger) (result error) {
	shutdown := observability.InitTracing(ctx, settings.ServiceName, settings.Version, settings.Environment)
	defer func() {
		stop, cancel := context.WithTimeout(context.WithoutCancel(ctx), settings.ShutdownTimeout)
		defer cancel()

		result = errors.Join(result, shutdown(stop))
	}()

	startup, cancel := context.WithTimeout(ctx, settings.StartupTimeout)
	database := database.Open(startup, settings.DatabaseURL)

	cancel()

	defer func() { result = errors.Join(result, database.Close()) }()

	connection := temporal.Connect(ctx, settings, logger)
	defer connection.Close()

	bucket := lo.Must(objects.OpenLocal(settings.UploadDirectory))
	defer func() { result = errors.Join(result, bucket.Close()) }()

	parser := activityfiles.NewParser(bucket, activityfiles.NewOfflineLocator())
	repository := storage.NewRepository(database.Client)
	store := storage.NewActivityFiles(bucket, repository)
	processor := NewProcessor(repository, parser)
	runner := worker.New(connection, activitymodel.TaskQueue, worker.Options{WorkerStopTimeout: settings.ShutdownTimeout})

	register(runner, store, processor)

	lo.Must0(runner.Start())
	defer runner.Stop()

	logger.Info("Activity import worker started", "task_queue", activitymodel.TaskQueue)

	<-ctx.Done()

	return nil
}
