package workflows

import (
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"go.temporal.io/sdk/workflow"
)

// matchStages shares the normal and targeted stage order. Each completed or
// partially failed stage publishes its current facts before returning.
func matchStages(ctx workflow.Context, reference activity.Reference, segmentID *uuid.UUID, rematch bool) error {
	match, views := MatchActivitySegments, CreateActivityEffortViews
	arguments := []any{reference}

	if segmentID != nil {
		match, views = MatchSegment, CreateEffortViews

		arguments = append(arguments, *segmentID)

		if rematch {
			match = RematchSegment
		}
	}

	matchErr := workflow.ExecuteActivity(ctx, match, arguments...).Get(ctx, nil)
	summaryErr := publishMatchingSummary(ctx, reference)

	if matchErr != nil || summaryErr != nil {
		return errors.Join(matchErr, summaryErr)
	}

	viewsErr := workflow.ExecuteActivity(ctx, views, arguments...).Get(ctx, nil)

	return errors.Join(viewsErr, publishMatchingSummary(ctx, reference))
}
