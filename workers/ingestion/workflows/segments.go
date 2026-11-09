package workflows

import (
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	CreateActivityEffortViews    = "activity.create-effort-views"
	MatchActivitySegments        = "activity.match-all-segments"
	CreateEffortViews            = "segment.create-effort-views"
	CreateOverallStandings       = "segment.create-overall-standings"
	CreateStandings              = "segment.create-standings"
	CreateAchievements           = "segment.create-achievements"
	SegmentRebuildWorkflow       = "segments.rebuild"
	SegmentRebuildPagesWorkflow  = "segments.rebuild-pages"
	SegmentMatchesWorkflow       = "activity.match-segments"
	MatchSegment                 = "activity.match-segment"
	RematchSegment               = "activity.rematch-segment"
	ListSegmentDefinitions       = "segments.list-definitions"
	ListGlobalSegmentDefinitions = "segments.list-global-definitions"
	ListSegmentActivities        = "segments.list-activities"
	ListGlobalSegmentActivities  = "segments.list-global-activities"
)

// rebuildSegment publishes only the requested definition after all history pages settle.
func rebuildSegment(ctx workflow.Context, owner, segmentID uuid.UUID, rematch bool) error {
	child := workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{WaitForCancellation: true})
	matchErr := workflow.ExecuteChildWorkflow(child, SegmentRebuildPagesWorkflow, segmentHistoryArguments(owner, segmentID, uuid.Nil, rematch)...).
		Get(child, nil)

	if ctx.Err() != nil {
		return ctx.Err()
	}

	if temporal.IsCanceledError(matchErr) {
		return matchErr
	}

	publishErr := publishSegment(analysisOptions(ctx), owner, segmentID)
	if publishErr == nil {
		publishErr = refreshActivityAchievements(ctx, owner)
	}

	if publishErr != nil {
		workflow.GetLogger(ctx).Error("Segment matching settled; aggregate publication failed", "error", publishErr)
	}

	if matchErr != nil {
		return matchErr
	}

	return publishErr
}

// SegmentRebuildPages targets one definition across bounded selected-history pages.
func SegmentRebuildPages(ctx workflow.Context, owner, segmentID, after uuid.UUID, rematch bool) error {
	ctx = analysisOptions(ctx)

	var references []activity.Reference
	if err := workflow.ExecuteActivity(ctx, ListGlobalSegmentActivities, after, segmentID).Get(ctx, &references); err != nil {
		return err
	}

	for _, reference := range references {
		if err := matchAndProject(ctx, reference, segmentID, rematch); err != nil {
			return err
		}

		after = reference.ID
	}

	if err := publishSegmentPage(ctx, segmentID, references); err != nil {
		return err
	}

	if len(references) == 25 {
		return workflow.NewContinueAsNewError(ctx, SegmentRebuildPagesWorkflow, segmentHistoryArguments(owner, segmentID, after, rematch)...)
	}

	return nil
}

// SegmentMatches produces per-activity facts only; the enclosing operation publishes aggregates.
func SegmentMatches(ctx workflow.Context, reference activity.Reference) error {
	return matchStages(analysisOptions(ctx), reference, nil, false)
}

func matchAndProject(ctx workflow.Context, reference activity.Reference, segmentID uuid.UUID, rematch bool) error {
	err := matchStages(ctx, reference, &segmentID, rematch)
	if err != nil {
		return errors.Join(err, recordFailure(ctx, RecordMatchingFailure, reference, err))
	}

	return nil
}

// Explicit rematching is an operation option. Ordinary backfills keep their compact inputs.
func segmentHistoryArguments(owner, id, after uuid.UUID, rematch bool) []any {
	arguments := []any{owner, id, after}
	if rematch {
		arguments = append(arguments, true)
	}

	return arguments
}
