package application

import (
	"context"
	"log/slog"

	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/storage/bucket"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/uploadhistory"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/samber/lo"
	"go.temporal.io/sdk/client"
)

func startUploads(
	ctx context.Context, settings config.Config, logger *slog.Logger, database *ent.Client, connection client.Client,
) (*uploads.Service, func()) {
	storage := lo.Must(bucket.OpenLocal(settings.UploadDirectory))
	service := uploads.NewService(storage, connection, uploadhistory.New(database)).WithWorkflowMetadata(settings.TemporalWorkflowSearchAttributes)

	return service, func() {
		if err := storage.Close(); err != nil {
			logger.ErrorContext(ctx, "Close activity bucket", "error", err)
		}
	}
}
