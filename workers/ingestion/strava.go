package ingestion

import (
	"context"
	"log/slog"

	"github.com/ericbutera/move/internal/core/config"
	integration "github.com/ericbutera/move/internal/integrations/strava"
	accountstorage "github.com/ericbutera/move/internal/integrations/strava/account/storage"
	"github.com/ericbutera/move/internal/integrations/strava/processing"
	consumer "github.com/ericbutera/move/internal/integrations/strava/sync"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/bucket"
	"github.com/ericbutera/move/internal/storage/ent"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/samber/lo"
	"go.temporal.io/sdk/worker"
)

func registerStrava(ctx context.Context,
	settings config.Config,
	database *ent.Client,
	objects *bucket.Bucket,
	runner worker.Registry,
	logger *slog.Logger,
) func() {
	if !settings.StravaEnabled {
		return func() {}
	}

	auth := settings.StravaAuthorization
	connection := lo.Must(integration.NewConnection(integration.ClientConfig{
		Address:    auth.Address,
		ServerName: auth.ServerName,
		Principal:  auth.Principal,
		CertFile:   auth.CertFile,
		KeyFile:    auth.KeyFile,
		CAFile:     auth.CAFile,
		Timeout:    auth.Timeout,
	}))
	processing.Register(runner, &processing.Activities{
		Receipts:    consumer.NewRepository(database),
		Connections: gatewayv1.NewConnectionServiceClient(connection),

		Accounts: accountstorage.NewRepository(database, auth.AppID),
		Records:  activities.NewRepository(database),

		Sources: gatewayv1.NewRetainedSourceServiceClient(connection), Objects: objects, AppID: auth.AppID,
	})

	return func() {
		if err := connection.Close(); err != nil {
			logger.ErrorContext(ctx, "Close Strava worker client", "error", err)
		}
	}
}
