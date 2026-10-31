package bulk

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/ericbutera/move/internal/bulk"
	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/core/observability"
	"github.com/ericbutera/move/internal/core/temporal"
	bulkstorage "github.com/ericbutera/move/internal/storage/bulk"
	"github.com/ericbutera/move/internal/storage/database"
	"github.com/ericbutera/move/internal/storage/imports"
	"github.com/samber/lo"
	"go.temporal.io/sdk/worker"
)

// Run owns the bulk queue; the existing native import worker owns activity publication.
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

	lo.Must0(os.MkdirAll(settings.UploadDirectory, 0o700))
	lo.Must0(os.MkdirAll(settings.BulkDirectory, 0o700))

	repository := bulkstorage.NewRepository(database.Client)
	// This is the native importer's retained-source directory, never the upload service or its jobs.
	retention := NewRetention(
		settings.BulkDirectory, settings.UploadDirectory, imports.NewRepository(database.Client), repository,
	)
	metrics := observability.NewPrometheusRegistry("bulk_worker")
	processor := NewProcessor(repository, retention, logger, metrics)
	runner := worker.New(connection, bulk.TaskQueue, worker.Options{
		WorkerStopTimeout: settings.ShutdownTimeout, MaxConcurrentActivityExecutionSize: 2,
	})
	Register(runner, processor)

	lo.Must0(runner.Start())
	defer runner.Stop()

	server := &http.Server{
		Addr: settings.BulkMetricsAddr, Handler: metrics.Handler(), ReadHeaderTimeout: settings.RequestTimeout,
	}

	stopped := make(chan error, 1)
	go func() { stopped <- server.ListenAndServe() }()

	defer func() {
		stop, stopCancel := context.WithTimeout(context.WithoutCancel(ctx), settings.ShutdownTimeout)
		defer stopCancel()

		result = errors.Join(result, server.Shutdown(stop))
	}()

	logger.InfoContext(ctx, "Bulk import worker started", "task_queue", bulk.TaskQueue)

	select {
	case <-ctx.Done():
		return nil
	case err := <-stopped:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return err
	}
}
