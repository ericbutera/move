package workflows

import (
	"errors"

	"github.com/ericbutera/move/internal/segment"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const SetSegmentProcessing = "segment.set-processing-state"

// SegmentRebuild records the outcome without clearing the last completed results.
func SegmentRebuild(ctx workflow.Context, reference segment.Reference) error {
	ctx = analysisOptions(ctx)

	var current bool

	result := workflow.ExecuteActivity(ctx, SetSegmentProcessing, reference, segment.ProcessingPending).
		Get(ctx, &current)
	if result == nil {
		if !current {
			return nil
		}

		result = rebuildSegment(ctx, reference.UserID, reference.ID)
	}

	status := segment.ProcessingReady
	if result != nil {
		status = segment.ProcessingFailed
		if temporal.IsCanceledError(result) {
			status = segment.ProcessingCancelled
		}
	}

	cleanup, _ := workflow.NewDisconnectedContext(ctx)
	statusErr := workflow.ExecuteActivity(cleanup, SetSegmentProcessing, reference, status).Get(cleanup, nil)

	return errors.Join(result, statusErr)
}
