package workflows

import (
	"errors"

	"github.com/google/uuid"
	"go.temporal.io/sdk/workflow"
)

const (
	RefreshSegmentsWorkflow = "segments.refresh-analytics"
	CreateSplitBests        = "segments.create-split-bests"
)

// RefreshSegments publishes standings and earned history once per definition for an operation.
func RefreshSegments(ctx workflow.Context, owner, after uuid.UUID) error {
	ctx = analysisOptions(ctx)

	var ids []uuid.UUID
	if err := workflow.ExecuteActivity(ctx, ListGlobalSegmentDefinitions, after).Get(ctx, &ids); err != nil {
		return err
	}

	for _, id := range ids {
		if err := publishSegment(ctx, owner, id); err != nil {
			return err
		}

		after = id
	}

	if len(ids) == 25 {
		return workflow.NewContinueAsNewError(ctx, RefreshSegments, owner, after)
	}

	return refreshActivityAchievements(ctx, owner)
}

func publishPersonalSegment(ctx workflow.Context, owner, segmentID uuid.UUID) error {
	standingsErr := workflow.ExecuteActivity(ctx, CreateStandings, owner, segmentID).Get(ctx, nil)
	splitErr := workflow.ExecuteActivity(ctx, CreateSplitBests, owner, segmentID).Get(ctx, nil)
	awardsErr := workflow.ExecuteActivity(ctx, CreateAchievements, owner, segmentID).Get(ctx, nil)

	return errors.Join(standingsErr, splitErr, awardsErr)
}

func publishSegment(ctx workflow.Context, owner, segmentID uuid.UUID) error {
	personalErr := publishPersonalSegment(ctx, owner, segmentID)
	overallErr := workflow.ExecuteActivity(ctx, CreateOverallStandings, segmentID).Get(ctx, nil)

	return errors.Join(personalErr, overallErr)
}
