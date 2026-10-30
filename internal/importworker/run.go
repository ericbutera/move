// Package importworker wires the metadata importer without provider credentials.
package importworker

import (
	"context"
	"errors"
	"log/slog"

	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/core/observability"
	"github.com/ericbutera/move/internal/core/temporal"
	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/storage/database"
	"github.com/ericbutera/move/internal/storage/imports"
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

	parser := recording.NewParser(settings.UploadDirectory, recording.NewOfflineLocator())
	repository := imports.NewRepository(database.Client)
	activities := importer.NewActivities(repository, parser)
	runner := worker.New(connection, importer.TaskQueue, worker.Options{WorkerStopTimeout: settings.ShutdownTimeout})
	importer.Register(runner, activities)
	uploads.Register(runner, uploads.NewRecordingStore(settings.UploadDirectory, repository))

	lo.Must0(runner.Start())
	defer runner.Stop()

	logger.Info("Activity import worker started", "task_queue", importer.TaskQueue)
	<-ctx.Done()

	return nil
}
