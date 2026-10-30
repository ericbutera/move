package strava

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

const runTimeout = 48 * time.Hour

// CaptureWorkflow preserves the single-activity entry point while source I/O is deferred.
func CaptureWorkflow(ctx workflow.Context, input CaptureInput) (ChangeResult, error) {
	return ChangeWorkflow(ctx, ChangeInput{Scope: input.Scope, ActivityID: input.ActivityID, Operation: UpsertOperation})
}

// ChangeWorkflow deliberately performs no I/O until the retained gateway-source adapter is implemented.
func ChangeWorkflow(_ workflow.Context, input ChangeInput) (ChangeResult, error) {
	if err := input.Validate(); err != nil {
		return ChangeResult{}, err
	}

	return ChangeResult{ChangeInput: input, Status: Deferred}, nil
}
