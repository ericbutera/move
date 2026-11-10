package workflows

import (
	"errors"

	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	SetSegmentProcessing    = "segment.set-processing-state"
	ApplySegmentReplacement = "segment.replace-route"
)

// SegmentRebuild shares the paged engine between new definitions and explicit
// rebuilds. Activity highlights are published after that history settles.
func SegmentRebuild(ctx workflow.Context, reference segment.Reference) error {
	ctx = analysisOptions(ctx)

	reference, err := replaceSegmentRoute(ctx, reference)
	if err != nil {
		return finishRegenerationHistory(ctx, segment.RegenerationHistory{Definition: reference}, err)
	}

	reference.Rematch = true
	history := segment.RegenerationHistory{Definition: reference}

	historyErr := workflow.ExecuteChildWorkflow(regenerationChild(ctx, workflow.GetInfo(ctx).WorkflowExecution.ID+":history"),
		SegmentRegenerationHistoryWorkflow, history).Get(ctx, nil)
	if ctx.Err() != nil {
		return ctx.Err()
	}

	if temporal.IsCanceledError(historyErr) {
		return historyErr
	}

	highlights := segment.RegenerationHighlights{Segments: []uuid.UUID{reference.ID}}

	highlightErr := workflow.ExecuteChildWorkflow(regenerationChild(ctx, workflow.GetInfo(ctx).WorkflowExecution.ID+":highlights"),
		SegmentRegenerationHighlightsWorkflow, highlights).Get(ctx, nil)
	if highlightErr != nil {
		return finishRegenerationHistory(ctx, history, errors.Join(historyErr, highlightErr))
	}

	return historyErr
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
