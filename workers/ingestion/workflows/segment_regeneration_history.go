package workflows

import (
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	SegmentRegenerationHistoryWorkflow = "segments.regenerate-history"
	RematchSegmentPage                 = "segment.rematch-history-page"
	PublishRegenerationMatching        = "segment.publish-matching-page"
	CreateRegenerationViews            = "segment.create-effort-view-page"
	ListRegenerationRiders             = "segments.list-regeneration-riders"
	regenerationPagesPerRun            = 10
)

// RegenerateSegmentHistory checkpoints bounded pages and publishes each rider's
// segment aggregates only after matching the complete selected history.
func RegenerateSegmentHistory(ctx workflow.Context, state segment.RegenerationHistory) error {
	if err := state.Validate(); err != nil {
		return temporal.NewNonRetryableApplicationError("Invalid segment", "InvalidSegmentRegeneration", err)
	}

	ctx = analysisOptions(ctx)

	if !state.Started {
		var current bool
		if err := workflow.ExecuteActivity(ctx, SetSegmentProcessing, state.Definition, segment.ProcessingPending).Get(ctx, &current); err != nil {
			return finishRegenerationHistory(ctx, state, err)
		}

		if !current {
			return nil
		}

		state.Started = true
	}

	err := regenerateHistory(ctx, &state)
	if workflow.IsContinueAsNewError(err) {
		return err
	}

	return finishRegenerationHistory(ctx, state, err)
}

func regenerateHistory(ctx workflow.Context, state *segment.RegenerationHistory) error {
	for range regenerationPagesPerRun {
		var done bool

		var err error
		if state.Publishing {
			done, err = regenerateRiderPage(ctx, state)
		} else {
			err = regenerateMatchPage(ctx, state)
		}

		if err != nil {
			return err
		}

		if done {
			return workflow.ExecuteActivity(ctx, CreateOverallStandings, state.Definition.ID).Get(ctx, nil)
		}
	}

	return workflow.NewContinueAsNewError(ctx, SegmentRegenerationHistoryWorkflow, *state)
}

func regenerateMatchPage(ctx workflow.Context, state *segment.RegenerationHistory) error {
	var references []activity.Reference
	if err := workflow.ExecuteActivity(ctx, ListGlobalSegmentActivities, state.ActivityAfter, state.Definition.ID).Get(ctx, &references); err != nil {
		return err
	}

	if len(references) == 0 {
		state.Publishing = true

		return nil
	}
	// Keep listing in its own completed event: retrying a combined list/write
	// activity would lose far-away rows after their zero markers were committed.
	page := segment.RegenerationPage{Definition: state.Definition, Activities: references}

	// A shortened result must not overwrite the frozen page through shared storage.
	var views []activity.Reference

	matchErr := workflow.ExecuteActivity(ctx, RematchSegmentPage, page).Get(ctx, &views)
	if matchErr != nil {
		views = references
	}

	summaryErr := workflow.ExecuteActivity(ctx, PublishRegenerationMatching, references).Get(ctx, nil)

	var viewErr, readyErr error
	if matchErr != nil || len(views) > 0 {
		viewErr = workflow.ExecuteActivity(ctx, CreateRegenerationViews, views, state.Definition.ID).Get(ctx, nil)
		readyErr = workflow.ExecuteActivity(ctx, PublishRegenerationMatching, references).Get(ctx, nil)
	}

	state.Failed = state.Failed || errors.Join(matchErr, summaryErr, viewErr, readyErr) != nil
	state.Checked += len(references)
	state.ActivityAfter = references[len(references)-1].ID

	return ctx.Err()
}

func regenerateRiderPage(ctx workflow.Context, state *segment.RegenerationHistory) (bool, error) {
	var riders []uuid.UUID
	if err := workflow.ExecuteActivity(ctx, ListRegenerationRiders, []uuid.UUID{state.Definition.ID}, state.RiderAfter).Get(ctx, &riders); err != nil {
		return false, err
	}

	for _, owner := range riders {
		err := publishPersonalSegment(ctx, owner, state.Definition.ID)
		state.Failed = state.Failed || err != nil
		state.RiderAfter = owner

		if ctx.Err() != nil {
			return false, ctx.Err()
		}
	}

	return len(riders) < segment.RegenerationPageSize, nil
}

func finishRegenerationHistory(ctx workflow.Context, state segment.RegenerationHistory, result error) error {
	status := segment.ProcessingReady
	if result != nil || state.Failed {
		status = segment.ProcessingFailed
	}

	if temporal.IsCanceledError(result) {
		status = segment.ProcessingCancelled
	}

	cleanup, _ := workflow.NewDisconnectedContext(ctx)

	statusErr := workflow.ExecuteActivity(cleanup, SetSegmentProcessing, state.Definition, status).Get(cleanup, nil)
	if state.Failed {
		result = errors.Join(result, temporal.NewNonRetryableApplicationError("Some history pages failed", SegmentRegenerationFailed, nil))
	}

	return errors.Join(result, statusErr)
}
