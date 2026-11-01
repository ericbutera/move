package application

import (
	"context"
	"log/slog"

	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/core/temporal"
	"github.com/ericbutera/move/internal/storage/objects"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/samber/lo"
)

func startUploads(
	ctx context.Context, settings config.Config, logger *slog.Logger,
) (*uploads.Service, func()) {
	connection := temporal.Connect(ctx, settings, logger)
	bucket := lo.Must(objects.OpenLocal(settings.UploadDirectory))
	service := uploads.NewService(bucket, connection)

	return service, func() {
		connection.Close()

		if err := bucket.Close(); err != nil {
			logger.ErrorContext(ctx, "Close activity object storage", "error", err)
		}
	}
}
