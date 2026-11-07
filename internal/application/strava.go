package application

import (
	"context"
	"log/slog"
	"time"

	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/core/temporal"
	integration "github.com/ericbutera/move/internal/integrations/strava"
	"github.com/ericbutera/move/internal/integrations/strava/account"
	accountstorage "github.com/ericbutera/move/internal/integrations/strava/account/storage"
	"github.com/ericbutera/move/internal/integrations/strava/processing"
	consumer "github.com/ericbutera/move/internal/integrations/strava/sync"
	"github.com/ericbutera/move/internal/storage/ent"
	ingestion "github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/samber/lo"
)

type stravaRuntime struct {
	Service *account.Service
	Stopped chan error
	close   func()
}

// startStrava wires the API account service, authenticated gateway receiver and
// pending first-connect backfill dispatcher. close shuts down these API-owned
// clients and listeners; accepted Temporal workflows continue independently.
func startStrava(ctx context.Context,
	settings config.Config,
	logger *slog.Logger,
	database *ent.Client,
) *stravaRuntime {
	result := &stravaRuntime{Stopped: make(chan error, 1), close: func() {}}

	repository := accountstorage.NewRepository(database, settings.StravaAuthorization.AppID)
	if !settings.StravaEnabled {
		result.Service = account.NewService(repository, nil)

		return result
	}

	temporalClient := temporal.Connect(ctx, settings, logger)
	background, cancel := context.WithCancel(ctx)

	var authorization *integration.AuthorizationClient

	closeClient := func() {}

	if settings.StravaAuthorization.Enabled {
		client, connection := lo.Must2(integration.NewAuthorizationClient(settings.StravaAuthorization))
		authorization = client
		closeClient = func() {
			if err := connection.Close(); err != nil {
				logger.ErrorContext(ctx, "Close Strava client", "error", err)
			}
		}
	}

	if authorization == nil {
		result.Service = account.NewService(repository, nil)
	} else {
		result.Service = account.NewService(repository, authorization)
	}

	var receiver *consumer.Server

	if settings.StravaSync.Enabled {
		receipts := consumer.NewRepository(database)

		receiver = consumer.Listen(ctx, settings.StravaSync, consumer.NewService(receipts,
			consumer.NewTemporalSubmitter(temporalClient, ingestion.TaskQueue).WithWorkflowMetadata(settings.TemporalWorkflowSearchAttributes), time.Now), settings.ShutdownTimeout)
		go func() {
			if err := receiver.Wait(background); err != nil {
				result.Stopped <- err
			}
		}()
	}

	done := make(chan struct{})
	go func() {
		defer close(done)

		processing.DispatchBackfills(background,
			database,
			temporalClient,
			ingestion.TaskQueue,
			processing.BackfillConfig{AppID: settings.StravaAuthorization.AppID, Indexed: settings.TemporalWorkflowSearchAttributes},
			logger)
	}()

	result.close = func() {
		cancel()

		if receiver != nil {
			receiver.Close()
		}

		<-done
		temporalClient.Close()
		closeClient()
	}

	return result
}
