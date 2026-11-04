// Package workflows defines bounded fitness update and daily parent DAGs.
package workflows

import (
	"errors"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	RebuildWorkflow             = "fitness.rebuild"
	UpdateWorkflow              = "fitness.update"
	RecordFitnessRebuildFailure = "fitness.record-rebuild-failure"
	CreateActivityLoad          = "activity.create-load"
	PublishFitnessDays          = "fitness.publish-days"
	ListFitnessActivities       = "fitness.list-activities"
	ListPendingActivityLoads    = "fitness.list-pending-loads"
	ListFitnessOwners           = "fitness.list-owners"
	PageSize                    = 25
)

// FitnessRebuild backfills bounded selected history, then publishes the dirty suffix.
func FitnessRebuild(ctx workflow.Context, owner, after uuid.UUID) error {
	ctx = withOptions(ctx)

	var references []activity.Reference

	if err := workflow.ExecuteActivity(ctx, ListFitnessActivities, owner, after).Get(ctx, &references); err != nil {
		return fitnessResult(ctx, owner, err)
	}

	for _, reference := range references {
		if err := workflow.ExecuteActivity(ctx, CreateActivityLoad, reference).Get(ctx, nil); err != nil {
			return fitnessResult(ctx, owner, err)
		}

		after = reference.ID
	}

	if len(references) == PageSize {
		return workflow.NewContinueAsNewError(ctx, FitnessRebuild, owner, after)
	}

	if err := workflow.ExecuteActivity(ctx, PublishFitnessDays, owner).Get(ctx, nil); err != nil {
		return fitnessResult(ctx, owner, err)
	}

	return fitnessResult(ctx, owner, nil)
}

// FitnessUpdate refreshes only missing load facts before publishing this owner's history once.
func FitnessUpdate(ctx workflow.Context, owner, after uuid.UUID) error {
	ctx = withOptions(ctx)

	var references []activity.Reference

	if err := workflow.ExecuteActivity(ctx, ListPendingActivityLoads, owner, after).Get(ctx, &references); err != nil {
		return fitnessResult(ctx, owner, err)
	}

	for _, reference := range references {
		if err := workflow.ExecuteActivity(ctx, CreateActivityLoad, reference).Get(ctx, nil); err != nil {
			return fitnessResult(ctx, owner, err)
		}

		after = reference.ID
	}

	if len(references) == PageSize {
		return workflow.NewContinueAsNewError(ctx, FitnessUpdate, owner, after)
	}

	return fitnessResult(ctx, owner, workflow.ExecuteActivity(ctx, PublishFitnessDays, owner).Get(ctx, nil))
}

func withOptions(ctx workflow.Context) workflow.Context {
	return workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 5 * time.Minute, RetryPolicy: &temporal.RetryPolicy{MaximumAttempts: 3},
	})
}

func fitnessResult(ctx workflow.Context, owner uuid.UUID, failure error) error {
	message := ""

	if failure != nil {
		message = "Fitness history could not be updated. Rebuild history to try again."
	}

	recordErr := workflow.ExecuteActivity(ctx, RecordFitnessRebuildFailure, owner, message).Get(ctx, nil)

	return errors.Join(failure, recordErr)
}
