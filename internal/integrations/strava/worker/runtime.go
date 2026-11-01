package worker

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/ericbutera/move/internal/core/observability"
	"github.com/ericbutera/move/internal/core/temporal"
	integration "github.com/ericbutera/move/internal/integrations/strava"
	consumer "github.com/ericbutera/move/internal/integrations/strava/activities"
	stravafiles "github.com/ericbutera/move/internal/integrations/strava/files"
	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	storage "github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/database"
	"github.com/ericbutera/move/internal/storage/objects"
	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/samber/lo"
	"go.temporal.io/sdk/worker"
)

func Run(ctx context.Context, settings Config, logger *slog.Logger) (result error) {
	shutdown := observability.InitTracing(ctx, settings.ServiceName, settings.Version, settings.Environment)
	defer func() {
		stop, cancel := context.WithTimeout(context.WithoutCancel(ctx), settings.ShutdownTimeout)
		defer cancel()

		result = errors.Join(result, shutdown(stop))
	}()

	startup, cancel := context.WithTimeout(ctx, settings.StartupTimeout)
	database := database.Open(startup, settings.DatabaseURL)
	deliveries := consumer.NewRepository(database.Client)
	lo.Must0(deliveries.Ready(startup))
	cancel()

	defer func() { result = errors.Join(result, database.Close()) }()

	connection := temporal.Connect(ctx, settings.Config, logger)
	defer connection.Close()

	fileConnection := lo.Must(integration.NewConnection(settings.Files))
	defer func() { result = errors.Join(result, fileConnection.Close()) }()

	bucket := lo.Must(objects.OpenLocal(settings.UploadDirectory))
	defer func() { result = errors.Join(result, bucket.Close()) }()

	repository := storage.NewRepository(database.Client)
	reader := stravafiles.NewClient(
		stravav1.NewRetainedSourceServiceClient(fileConnection), settings.Files.Timeout,
	)
	steps := NewProcessor(
		deliveries, repository, storage.NewActivityFiles(bucket, repository), reader, settings.Activities.AppID,
	)
	runner := worker.New(connection, workflows.TaskQueue, worker.Options{WorkerStopTimeout: settings.ShutdownTimeout})
	register(runner, steps)

	lo.Must0(runner.Start())
	defer runner.Stop()

	submitter := consumer.NewTemporalSubmitter(connection, workflows.TaskQueue)

	service := consumer.NewService(deliveries, submitter, time.Now)

	server := consumer.Listen(ctx, settings.Activities, service, settings.ShutdownTimeout)
	defer server.Close()

	logger.Info("Strava activity import worker started", "task_queue", workflows.TaskQueue)

	return server.Wait(ctx)
}
