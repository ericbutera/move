package application

import (
	"context"
	"log/slog"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/core/temporal"
	storageactivities "github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/samber/lo"
)

// Keep disabled services as nil interfaces so their endpoints report unavailability.
func startActivityServices(
	ctx context.Context, settings config.Config, database *ent.Client, logger *slog.Logger,
) (handlers.UploadService, handlers.ActivityService, func()) {
	if !settings.ImportsEnabled {
		return nil, nil, func() {}
	}

	connection := temporal.Connect(ctx, settings, logger)
	repository := storageactivities.NewRepository(database)
	service := lo.Must(uploads.NewService(
		settings.UploadDirectory, repository,
		uploads.NewTemporalSubmitter(connection),
	))

	return service, activities.NewService(repository), connection.Close
}
