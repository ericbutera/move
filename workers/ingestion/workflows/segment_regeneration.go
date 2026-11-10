package workflows

import (
	"time"

	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	SegmentRegenerationWorkflow      = "segments.regenerate-efforts"
	SegmentRegenerationProgressQuery = "segments.regeneration-progress"
	SegmentRegenerationFailed        = "SegmentRegenerationFailed"
)

func SegmentRebuildID(reference segment.Reference) string {
	return "segments:" + reference.UserID.String() + ":" + reference.ID.String() + ":" + reference.CreatedAt.UTC().Format(time.RFC3339Nano)
}

// RegenerateSegments serializes selected definitions, then publishes activity
// highlights once for the complete batch, including successful partial results.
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
		err := workflow.ExecuteChildWorkflow(regenerationChild(ctx, SegmentRebuildID(reference)),
			SegmentRegenerationHistoryWorkflow, segment.RegenerationHistory{Definition: reference}).Get(ctx, nil)
		if ctx.Err() != nil {
			return state, ctx.Err()
		}

		if temporal.IsCanceledError(err) {
			return state, err
		}

		recordRegenerationResult(&state, reference, err)
	}

	state.Phase = "publishing"
	highlights := segment.RegenerationHighlights{Segments: regenerationSegmentIDs(state)}

	err := workflow.ExecuteChildWorkflow(regenerationChild(ctx, workflow.GetInfo(ctx).WorkflowExecution.ID+":highlights"),
		SegmentRegenerationHighlightsWorkflow, highlights).Get(ctx, nil)
	if ctx.Err() != nil {
		return state, ctx.Err()
	}

	if temporal.IsCanceledError(err) {
		return state, err
	}

	if err != nil {
		state.Phase = "publication-failed"

		return state, temporal.NewNonRetryableApplicationError("Activity highlights could not be published", SegmentRegenerationFailed, err, state)
	}

	state.Phase = "finished"
	if state.Failed > 0 {
		return state, temporal.NewNonRetryableApplicationError("Some segments could not be regenerated", SegmentRegenerationFailed, nil, state)
	}

	return state, nil
}

func regenerationChild(ctx workflow.Context, id string) workflow.Context {
	return workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{
		WorkflowID:            id,
		WorkflowIDReusePolicy: enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE,
		ParentClosePolicy:     enums.PARENT_CLOSE_POLICY_REQUEST_CANCEL,
		WaitForCancellation:   true,
	})
}

func recordRegenerationResult(state *segment.Regeneration, reference segment.Reference, err error) {
	if err == nil {
		state.Processed++

		return
	}

	state.Failed++
	if len(state.Errors) < 20 {
		state.Errors = append(state.Errors, segment.RegenerationError{
			SegmentID: reference.ID, Message: "Regeneration failed or this segment is already being rebuilt. Inspect its task before retrying.",
		})
	}
}

func regenerationSegmentIDs(state segment.Regeneration) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(state.Segments))
	for _, reference := range state.Segments {
		ids = append(ids, reference.ID)
	}

	return ids
}
