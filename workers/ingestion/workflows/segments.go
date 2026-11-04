package workflows

import (
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	CreateEffortViews      = "segment.create-effort-views"
	CreateStandings        = "segment.create-standings"
	CreateAchievements     = "segment.create-achievements"
	SegmentRebuildWorkflow = "segments.rebuild"
	SegmentMatchesWorkflow = "activity.match-segments"
	MatchSegment           = "activity.match-segment"
	ListSegmentDefinitions = "segments.list-definitions"
	ListSegmentActivities  = "segments.list-activities"
)

// SegmentRebuild targets just the newly imported definition across bounded history.
func SegmentRebuild(ctx workflow.Context, owner, segmentID, after uuid.UUID) error {
	ctx = workflow.WithActivityOptions(ctx,
		workflow.ActivityOptions{
			StartToCloseTimeout: 5 * time.Minute,
			RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 3},
		})

	var references []activity.Reference
	if err := workflow.ExecuteActivity(ctx, ListSegmentActivities, owner, after).Get(ctx, &references); err != nil {
		return err
	}

	for _, reference := range references {
		if err := workflow.ExecuteActivity(ctx, MatchSegment, reference, segmentID).Get(ctx, nil); err != nil {
			return err
		}

		if err := workflow.ExecuteActivity(ctx, CreateEffortViews, reference, segmentID).Get(ctx, nil); err != nil {
			return err
		}

		if err := workflow.ExecuteActivity(ctx, CreateStandings, owner, segmentID).Get(ctx, nil); err != nil {
			return err
		}

		if err := workflow.ExecuteActivity(ctx, CreateAchievements, owner, segmentID).Get(ctx, nil); err != nil {
			return err
		}

		after = reference.ID
	}

	if len(references) == 25 {
		return workflow.NewContinueAsNewError(ctx, SegmentRebuild, owner, segmentID, after)
	}

	return nil
}

// SegmentMatches gives each fixed definition its own retryable Activity.
func SegmentMatches(ctx workflow.Context, reference activity.Reference, after uuid.UUID) error {
	ctx = workflow.WithActivityOptions(ctx,
		workflow.ActivityOptions{
			StartToCloseTimeout: 5 * time.Minute,
			RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 3},
		})

	var ids []uuid.UUID
	if err := workflow.ExecuteActivity(ctx, ListSegmentDefinitions, reference.UserID, after).Get(ctx, &ids); err != nil {
		return err
	}

	for _, id := range ids {
		if err := workflow.ExecuteActivity(ctx, MatchSegment, reference, id).Get(ctx, nil); err != nil {
			return err
		}

		if err := workflow.ExecuteActivity(ctx, CreateEffortViews, reference, id).Get(ctx, nil); err != nil {
			return err
		}

		if err := workflow.ExecuteActivity(ctx, CreateStandings, reference.UserID, id).Get(ctx, nil); err != nil {
			return err
		}

		if err := workflow.ExecuteActivity(ctx, CreateAchievements, reference.UserID, id).Get(ctx, nil); err != nil {
			return err
		}

		after = id
	}

	if len(ids) == 25 {
		return workflow.NewContinueAsNewError(ctx, SegmentMatches, reference, after)
	}

	return nil
}
