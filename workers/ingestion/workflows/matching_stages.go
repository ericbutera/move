package workflows

import (
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"go.temporal.io/sdk/workflow"
)

// matchStages runs the normal activity-import stages. Each completed or
// partially failed stage publishes its current facts before returning.
func matchStages(ctx workflow.Context, reference activity.Reference) error {
	arguments := []any{reference}
	matchErr := workflow.ExecuteActivity(ctx, MatchActivitySegments, arguments...).Get(ctx, nil)
	summaryErr := publishMatchingSummary(ctx, reference)

	if matchErr != nil || summaryErr != nil {
		return errors.Join(matchErr, summaryErr)
	}

	viewsErr := workflow.ExecuteActivity(ctx, CreateActivityEffortViews, arguments...).Get(ctx, nil)

	return errors.Join(viewsErr, publishMatchingSummary(ctx, reference))
}
