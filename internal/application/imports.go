package application

import (
	"context"
	"log/slog"

	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/core/temporal"
	storageactivities "github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/samber/lo"
)

// Keep disabled imports as a nil interface so the API does not register upload routes.
func startImports(
	ctx context.Context, settings config.Config, database *ent.Client, logger *slog.Logger,
) (handlers.UploadService, func()) {
	if !settings.ImportsEnabled {
		return nil, func() {}
	}

	connection := temporal.Connect(ctx, settings, logger)
	service := lo.Must(uploads.NewService(
		settings.UploadDirectory, storageactivities.NewRepository(database), uploads.NewTemporalSubmitter(connection),
	))

	return service, connection.Close
}
