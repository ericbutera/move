package workflows

import (
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	ReprocessUserWorkflow         = "activities.reprocess-user"
	ReprocessUserActivityWorkflow = "activity.reprocess-user-item"
	ListUserReprocessActivities   = "activities.list-user-reprocess"
	PrepareUserReprocess          = "activity.prepare-user-reprocess"
	UserReprocessProgressQuery    = "activities.reprocess-progress"
	maxUserReprocessErrors        = 20
)

// ReprocessUserActivities settles bounded owner-only pages and publishes aggregates once.
func ReprocessUserActivities(ctx workflow.Context, state activity.UserReprocessSummary, after uuid.UUID,
) (activity.UserReprocessSummary, error) {
	scope := state.Scope

	result := &state.Result
	if scope.UserID == uuid.Nil || scope.RequestedBy == uuid.Nil || scope.Before.IsZero() || scope.Total < 0 {
		return state, invalidUserReprocess()
	}

	ctx = analysisOptions(ctx)
	result.Phase = "processing"
	result.Errors = append([]activity.UserReprocessError{}, result.Errors...)

	if err := workflow.SetQueryHandler(ctx, UserReprocessProgressQuery, func() (activity.UserReprocessSummary, error) {
		return state, nil
	}); err != nil {
		return state, err
	}

	var references []activity.Reference
	if err := workflow.ExecuteActivity(ctx, ListUserReprocessActivities, scope, after).Get(ctx, &references); err != nil {
		return state, err
	}

	if err := validateUserReprocessPage(scope, after, references); err != nil {
		return state, err
	}

	for _, reference := range references {
		err := reprocessUserReference(ctx, reference)
		if ctx.Err() != nil {
			return state, ctx.Err()
		}

		if temporal.IsCanceledError(err) {
			return state, err
		}

		recordUserReprocess(result, reference.ID, err)
		after = reference.ID
	}

	if len(references) == 25 {
		return state, workflow.NewContinueAsNewError(ctx, ReprocessUserActivities, state, after)
	}

	result.Skipped += max(0, scope.Total-result.Processed-result.Failed-result.Skipped)

	result.Phase = "publishing"
	if result.Processed+result.Failed > 0 {
		if err := workflow.ExecuteChildWorkflow(ctx, FinalizeImportWorkflow, scope.UserID).Get(ctx, nil); err != nil {
			return state, temporal.NewNonRetryableApplicationError("Account results could not be published", "UserReprocessFailed", err, state)
		}
	}

	result.Phase = "finished"
	if result.Failed > 0 {
		return state, temporal.NewNonRetryableApplicationError("Some activities could not be reprocessed", "UserReprocessFailed", nil, state)
	}

	return state, nil
}

func invalidUserReprocess() error {
	return temporal.NewNonRetryableApplicationError("Invalid account reprocessing scope", "InvalidUserReprocess", nil)
}

func validateUserReprocessPage(scope activity.UserReprocessScope, after uuid.UUID, references []activity.Reference) error {
	if len(references) > 25 {
		return invalidUserReprocess()
	}

	for _, reference := range references {
		if reference.UserID != scope.UserID || reference.ID.String() <= after.String() {
			return invalidUserReprocess()
		}

		after = reference.ID
	}

	return nil
}

func reprocessUserReference(ctx workflow.Context, reference activity.Reference) error {
	var replacement activity.Replacement
	if err := workflow.ExecuteActivity(ctx, PrepareUserReprocess, reference).Get(ctx, &replacement); err != nil {
		return err
	}

	child := workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{
		WorkflowID:          workflow.GetInfo(ctx).WorkflowExecution.RunID + "/activity/" + reference.ID.String(),
		WaitForCancellation: true,
	})

	return workflow.ExecuteChildWorkflow(child, ReprocessUserActivityWorkflow, replacement).Get(ctx, nil)
}

func recordUserReprocess(result *activity.UserReprocessResult, id uuid.UUID, err error) {
	failure, application := errors.AsType[*temporal.ApplicationError](err)
	switch {
	case err == nil:
		result.Processed++
	case application && failure.Type() == "UserReprocessSkipped":
		result.Skipped++
	default:
		result.Failed++
		if len(result.Errors) < maxUserReprocessErrors {
			result.Errors = append(result.Errors, activity.UserReprocessError{
				ActivityID: id,
				Message:    "Reprocessing failed; the original is retained. Inspect the activity's workflow for details.",
			})
		}
	}
}
