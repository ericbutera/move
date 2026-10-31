// Package importworker wires the metadata importer without provider credentials.
package importworker

import (
	"context"
	"errors"
	"log/slog"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/activities/files"
	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/core/observability"
	"github.com/ericbutera/move/internal/core/temporal"
	storageactivities "github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/database"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/samber/lo"
	"go.temporal.io/sdk/worker"
)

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

	parser := files.NewParser(settings.UploadDirectory, files.NewOfflineLocator())
	repository := storageactivities.NewRepository(database.Client)
	processor := activities.NewProcessor(repository, parser)
	runner := worker.New(connection, activities.TaskQueue, worker.Options{WorkerStopTimeout: settings.ShutdownTimeout})
	activities.Register(runner, processor)
	uploads.Register(runner, uploads.NewActivityStore(settings.UploadDirectory, repository))

	lo.Must0(runner.Start())
	defer runner.Stop()

	logger.Info("Activity import worker started", "task_queue", activities.TaskQueue)
	<-ctx.Done()

	return nil
}
