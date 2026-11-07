package processing

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/ericbutera/move/internal/core/workflowmetadata"
	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/stravaconnection"
	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
)

type BackfillConfig struct {
	AppID   string
	Indexed bool
}

// DispatchBackfills recovers the connection's pending first-import handoff after API restarts.
func DispatchBackfills(ctx context.Context,
	database *ent.Client,
	temporal client.Client,
	queue string,
	settings BackfillConfig,
	logger *slog.Logger,
) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		if err := submitBackfills(ctx, database, temporal, queue, settings); err != nil && ctx.Err() == nil {
			logger.ErrorContext(ctx, "Enqueue Strava backfill", "error", err)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func submitBackfills(ctx context.Context, database *ent.Client, temporal client.Client, queue string, settings BackfillConfig) error {
	rows, err := database.StravaConnection.Query().Where(
		stravaconnection.AppIDEQ(settings.AppID),

		stravaconnection.BackfillPendingEQ(true)).WithUser().Limit(100).All(ctx)
	if err != nil {
		return err
	}

	for _, row := range rows {
		userID := row.Edges.User.Pid
		input := workflows.Connection{UserID: userID, LinkID: row.LinkID, Before: row.ConnectedAt}
		options := client.StartWorkflowOptions{
			ID: "strava/backfill/" + row.LinkID.String(), TaskQueue: queue,
			WorkflowIDReusePolicy:                    enums.WORKFLOW_ID_REUSE_POLICY_REJECT_DUPLICATE,
			WorkflowExecutionErrorWhenAlreadyStarted: true,
		}
		workflowmetadata.Apply(&options, settings.Indexed, workflowmetadata.Owner{UserID: userID, Provider: "strava"})
		_, err := temporal.ExecuteWorkflow(ctx, options, workflows.BackfillName, input, 1)

		_, already := errors.AsType[*serviceerror.WorkflowExecutionAlreadyStarted](err)
		if err != nil && !already {
			return err
		}

		if err := database.StravaConnection.UpdateOneID(row.ID).SetBackfillPending(false).Exec(ctx); err != nil {
			return err
		}
	}

	return nil
}
