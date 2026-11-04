// Package workflows defines ingestion and account DAGs for the strava-integration service.
package workflows

import (
	"time"

	"github.com/ericbutera/move/internal/activity"
	ingestion "github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"go.temporal.io/sdk/workflow"
)

const (
	ImportWorkflow     = "strava.activity.import"
	ConnectWorkflow    = "strava.connect"
	DisconnectWorkflow = "strava.disconnect"
	UpsertWorkflow     = "strava.upsert"
	FetchRawActivity   = "strava.fetch-raw-activity"
	ConnectActivity    = "strava.connect-account"
	DisconnectActivity = "strava.disconnect-account"
	UpsertActivity     = "strava.upsert-account"
)

func Ingestion(ctx workflow.Context, activityImport activity.Import, providerActivityID int64) (string, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 5 * time.Minute})

	var fetched activity.Import

	fetch := workflow.ExecuteActivity(ctx, FetchRawActivity, activityImport, providerActivityID)
	if err := fetch.Get(ctx, &fetched); err != nil {
		return "", err
	}

	var recordingID string

	err := workflow.ExecuteChildWorkflow(ctx, ingestion.ImportWorkflow, fetched).Get(ctx, &recordingID)
	if err != nil {
		return recordingID, err
	}

	return recordingID, ingestion.StartImportFinalization(ctx, fetched.UserID)
}

func Connect(ctx workflow.Context, userID uuid.UUID) error {
	return accountOperation(ctx, ConnectActivity, userID)
}

func Disconnect(ctx workflow.Context, userID uuid.UUID) error {
	return accountOperation(ctx, DisconnectActivity, userID)
}

func Upsert(ctx workflow.Context, userID uuid.UUID) error {
	return accountOperation(ctx, UpsertActivity, userID)
}

func accountOperation(ctx workflow.Context, operation string, userID uuid.UUID) error {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: time.Minute})

	return workflow.ExecuteActivity(ctx, operation, userID).Get(ctx, nil)
}
