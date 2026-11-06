package workflows

import (
	"errors"

	"github.com/ericbutera/move/internal/segment"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	SetSegmentProcessing    = "segment.set-processing-state"
	ApplySegmentReplacement = "segment.replace-route"
)

// SegmentRebuild records the outcome without clearing the last completed results.
func SegmentRebuild(ctx workflow.Context, reference segment.Reference) error {
	ctx = analysisOptions(ctx)
	reference, result := replaceSegmentRoute(ctx, reference)

	var current bool

	if result == nil {
		result = workflow.ExecuteActivity(ctx, SetSegmentProcessing, reference, segment.ProcessingPending).Get(ctx, &current)
	}

	if result == nil {
		if !current {
			return nil
		}

		result = rebuildSegment(ctx, reference.UserID, reference.ID, reference.Rematch)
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

func replaceSegmentRoute(ctx workflow.Context, reference segment.Reference) (segment.Reference, error) {
	if reference.Replacement == nil {
		return reference, nil
	}

	err := workflow.ExecuteActivity(ctx, ApplySegmentReplacement, reference).Get(ctx, nil)
	if err == nil {
		reference.SHA256 = reference.Replacement.Original.SHA256
		reference.Replacement = nil
	}

	return reference, err
}
