package ingestion

import (
	"context"
	"errors"
	"log/slog"

	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/core/observability"
	"github.com/ericbutera/move/internal/core/temporal"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/samber/lo"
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

	runner := worker.New(connection, workflows.TaskQueue, worker.Options{WorkerStopTimeout: settings.ShutdownTimeout})

	register(runner)

	lo.Must0(runner.Start())
	defer runner.Stop()

	logger.Info("Activity ingestion worker started", "task_queue", workflows.TaskQueue)

	<-ctx.Done()

	return nil
}
