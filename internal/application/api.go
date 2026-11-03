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
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/database"
	"github.com/ericbutera/move/internal/storage/users"
	"github.com/ericbutera/move/internal/uploads"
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

	uploadService, closeUploads := startUploads(ctx, settings, logger, connection.Client)
	defer closeUploads()

	transfers := lo.Must(uploads.NewResumable(filepath.Join(settings.UploadDirectory, "tus"),
		"/api"+uploads.ArchiveUploadPath+"/", uploadService))

	handler := api.NewServer(api.Options{
		Uploads:          uploadService,
		Archives:         uploadService,
		ArchiveTransfers: transfers,
		Activities:       services.NewActivities(activities.NewRepository(connection.Client)),
		Auth:             authentication,
		AllowedOrigins:   settings.CORSAllowedOrigins, ServiceName: settings.ServiceName, Version: settings.Version,
		Readiness: connection.SQLDB.PingContext, Logger: logger,
	})
	server := &http.Server{
		Addr: settings.APIAddr, Handler: handler,
		ReadHeaderTimeout: settings.RequestTimeout, ReadTimeout: settings.RequestTimeout,
		WriteTimeout: settings.RequestTimeout, IdleTimeout: settings.RequestTimeout,
	}

	stopped := make(chan error, 1)
	go func() { stopped <- server.ListenAndServe() }()

	logger.Info("API started", "address", settings.APIAddr)

	select {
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
