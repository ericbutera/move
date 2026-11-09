package workflows

import (
	"time"

	"github.com/ericbutera/move/internal/segment"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	SegmentRegenerationWorkflow      = "segments.regenerate"
	SegmentRegenerationProgressQuery = "segments.regeneration-progress"
	SegmentRegenerationFailed        = "SegmentRegenerationFailed"
)

func SegmentRebuildID(reference segment.Reference) string {
	return "segments:" + reference.UserID.String() + ":" + reference.ID.String() + ":" + reference.CreatedAt.UTC().Format(time.RFC3339Nano)
}

// RegenerateSegments waits for each ordinary segment rebuild before starting the
// next one. The bounded selection survives browser closure and worker restarts.
func RegenerateSegments(ctx workflow.Context, state segment.Regeneration) (segment.Regeneration, error) {
	if err := state.Validate(); err != nil {
		return state, temporal.NewNonRetryableApplicationError("Invalid segment selection", "InvalidSegmentRegeneration", err)
	}

	state.Phase = "processing"

	state.Errors = []segment.RegenerationError{}
	if err := workflow.SetQueryHandler(ctx, SegmentRegenerationProgressQuery, func() (segment.Regeneration, error) {
		return state, nil
	}); err != nil {
		return state, err
	}

	for _, reference := range state.Segments {
		child := workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{
			WorkflowID:            SegmentRebuildID(reference),
			WorkflowIDReusePolicy: enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE,
			ParentClosePolicy:     enums.PARENT_CLOSE_POLICY_REQUEST_CANCEL,
			WaitForCancellation:   true,
		})
		err := workflow.ExecuteChildWorkflow(child, SegmentRebuildWorkflow, reference).Get(child, nil)

		if ctx.Err() != nil {
			return state, ctx.Err()
		}

		if temporal.IsCanceledError(err) {
			return state, err
		}

		if err == nil {
			state.Processed++
		} else {
			state.Failed++
			if len(state.Errors) < 20 {
				state.Errors = append(state.Errors, segment.RegenerationError{
					SegmentID: reference.ID, Message: "Regeneration failed or this segment is already being rebuilt. Inspect its task before retrying.",
				})
			}
		}
	}

	state.Phase = "finished"
	if state.Failed > 0 {
		return state, temporal.NewNonRetryableApplicationError("Some segments could not be regenerated", SegmentRegenerationFailed, nil, state)
	}

	return state, nil
}
