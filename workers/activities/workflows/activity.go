// Package workflows contains the shared import and manual intake DAGs.
package workflows

import (
	"time"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/google/uuid"
	"go.temporal.io/sdk/workflow"
)

// ManualUpload delegates a completed upload to the shared importer.
func ManualUpload(ctx workflow.Context, input activityimport.Input) (uuid.UUID, error) {
	var id uuid.UUID

	err := workflow.ExecuteChildWorkflow(ctx, activityimport.Workflow, input).Get(ctx, &id)

	return id, err
}

// Import saves the original before creating its record. Parsing is deliberately absent.
func Import(ctx workflow.Context, input activityimport.Input) (uuid.UUID, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 5 * time.Minute})
	if err := workflow.ExecuteActivity(ctx, activityimport.StoreSourceActivity, input).Get(ctx, nil); err != nil {
		return uuid.Nil, err
	}

	err := workflow.ExecuteActivity(ctx, activityimport.CreateRecordActivity, input).Get(ctx, nil)

	return input.ID, err
}
