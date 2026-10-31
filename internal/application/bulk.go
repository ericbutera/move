package application

import (
	"context"
	"log/slog"

	"github.com/ericbutera/move/internal/bulk"
	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/core/temporal"
	bulkstorage "github.com/ericbutera/move/internal/storage/bulk"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/samber/lo"
)

func startBulk(
	ctx context.Context, settings config.Config, database *ent.Client, logger *slog.Logger,
) (*bulk.Service, *bulk.Store, func()) {
	if !settings.BulkEnabled {
		return nil, nil, func() {}
	}

	connection := temporal.Connect(ctx, settings, logger)
	store := lo.Must(bulk.NewStore(settings.BulkDirectory))
	service := bulk.NewService(bulkstorage.NewRepository(database), bulk.NewTemporalSubmitter(connection), store)

	return service, store, connection.Close
}
