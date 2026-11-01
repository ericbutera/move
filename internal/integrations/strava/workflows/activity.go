// Package workflows wires Strava intake and account operations; provider I/O is deferred.
package workflows

import (
	"time"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/google/uuid"
	"go.temporal.io/sdk/workflow"
)

const (
	ActivityWorkflow   = "strava.activity.import"
	ConnectWorkflow    = "strava.connect"
	DisconnectWorkflow = "strava.disconnect"
	UpsertWorkflow     = "strava.upsert"
	FetchActivity      = "strava.fetch-json"
	ConnectActivity    = "strava.connect-account"
	DisconnectActivity = "strava.disconnect-account"
	UpsertActivity     = "strava.upsert-account"
)

type ActivityInput struct {
	UserID     uuid.UUID
	ActivityID int64
}

func Activity(ctx workflow.Context, input ActivityInput) (uuid.UUID, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 5 * time.Minute})

	var file activityimport.Input
	if err := workflow.ExecuteActivity(ctx, FetchActivity, input).Get(ctx, &file); err != nil {
		return uuid.Nil, err
	}

	var id uuid.UUID

	err := workflow.ExecuteChildWorkflow(ctx, activityimport.Workflow, file).Get(ctx, &id)

	return id, err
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
