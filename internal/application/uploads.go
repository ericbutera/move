package application

import (
	"context"
	"log/slog"

	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/core/temporal"
	"github.com/ericbutera/move/internal/storage/bucket"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/uploadhistory"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/samber/lo"
)

func startUploads(
	ctx context.Context, settings config.Config, logger *slog.Logger, database *ent.Client,
) (*uploads.Service, func()) {
	connection := temporal.Connect(ctx, settings, logger)
	storage := lo.Must(bucket.OpenLocal(settings.UploadDirectory))
	service := uploads.NewService(storage, connection, uploadhistory.New(database))

	return service, func() {
		connection.Close()

		if err := storage.Close(); err != nil {
			logger.ErrorContext(ctx, "Close activity bucket", "error", err)
		}
	}
}
