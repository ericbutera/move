package workflows

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	CreateEffortViews           = "segment.create-effort-views"
	CreateStandings             = "segment.create-standings"
	CreateAchievements          = "segment.create-achievements"
	SegmentRebuildWorkflow      = "segments.rebuild"
	SegmentRebuildPagesWorkflow = "segments.rebuild-pages"
	SegmentMatchesWorkflow      = "activity.match-segments"
	MatchSegment                = "activity.match-segment"
	ListSegmentDefinitions      = "segments.list-definitions"
	ListSegmentActivities       = "segments.list-activities"
)

// SegmentRebuild publishes only the requested definition after all history pages settle.
func SegmentRebuild(ctx workflow.Context, owner, segmentID, after uuid.UUID) error {
	child := workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{WaitForCancellation: true})
	matchErr := workflow.ExecuteChildWorkflow(child, SegmentRebuildPagesWorkflow, owner, segmentID, after).Get(child, nil)

	if ctx.Err() != nil {
		return ctx.Err()
	}

	if temporal.IsCanceledError(matchErr) {
		return matchErr
	}

	publishErr := publishSegment(analysisOptions(ctx), owner, segmentID)
	if publishErr != nil {
		workflow.GetLogger(ctx).Error("Segment matching settled; aggregate publication failed", "error", publishErr)
	}

	if matchErr != nil {
		return matchErr
	}

	return publishErr
}

// SegmentRebuildPages targets one definition across bounded selected-history pages.
func SegmentRebuildPages(ctx workflow.Context, owner, segmentID, after uuid.UUID) error {
	ctx = analysisOptions(ctx)

	var references []activity.Reference
	if err := workflow.ExecuteActivity(ctx, ListSegmentActivities, owner, after).Get(ctx, &references); err != nil {
		return err
	}

	for _, reference := range references {
		if err := matchAndProject(ctx, reference, segmentID); err != nil {
			return err
		}

		after = reference.ID
	}

	if len(references) == 25 {
		return workflow.NewContinueAsNewError(ctx, SegmentRebuildPagesWorkflow, owner, segmentID, after)
	}

	return nil
}

// SegmentMatches produces per-activity facts only; the enclosing operation publishes aggregates.
func SegmentMatches(ctx workflow.Context, reference activity.Reference, after uuid.UUID) error {
	ctx = analysisOptions(ctx)

	var ids []uuid.UUID
	if err := workflow.ExecuteActivity(ctx, ListSegmentDefinitions, reference.UserID, after).Get(ctx, &ids); err != nil {
		return err
	}

	for _, id := range ids {
		if err := matchAndProject(ctx, reference, id); err != nil {
			return err
		}

		after = id
	}

	if len(ids) == 25 {
		return workflow.NewContinueAsNewError(ctx, SegmentMatchesWorkflow, reference, after)
	}

	return nil
}

func matchAndProject(ctx workflow.Context, reference activity.Reference, segmentID uuid.UUID) error {
	if err := workflow.ExecuteActivity(ctx, MatchSegment, reference, segmentID).Get(ctx, nil); err != nil {
		return err
	}

	return workflow.ExecuteActivity(ctx, CreateEffortViews, reference, segmentID).Get(ctx, nil)
}
