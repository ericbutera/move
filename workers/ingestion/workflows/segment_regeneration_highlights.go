package workflows

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"go.temporal.io/sdk/workflow"
)

const SegmentRegenerationHighlightsWorkflow = "segments.regenerate-highlights"

// RegenerateSegmentHighlights scans affected riders once for the entire batch,
// carrying both cursors across infrequent history rollovers.
func RegenerateSegmentHighlights(ctx workflow.Context, state segment.RegenerationHighlights) error {
	ctx = analysisOptions(ctx)

	for range regenerationPagesPerRun {
		if state.Owner == uuid.Nil {
			if len(state.Riders) == 0 {
				if err := workflow.ExecuteActivity(ctx, ListRegenerationRiders, state.Segments, state.OwnerAfter).Get(ctx, &state.Riders); err != nil {
					return err
				}
			}

			if len(state.Riders) == 0 {
				return nil
			}

			state.Owner = state.Riders[0]
			state.Riders = state.Riders[1:]
		}

		var references []activity.Reference
		if err := workflow.ExecuteActivity(ctx, ListSegmentActivities, state.Owner, state.ActivityAfter).Get(ctx, &references); err != nil {
			return err
		}

		if len(references) > 0 {
			if err := workflow.ExecuteActivity(ctx, CreateActivityAchievements, references).Get(ctx, nil); err != nil {
				return err
			}

			state.ActivityAfter = references[len(references)-1].ID
		}

		if len(references) < segment.RegenerationPageSize {
			state.OwnerAfter, state.Owner, state.ActivityAfter = state.Owner, uuid.Nil, uuid.Nil
		}
	}

	return workflow.NewContinueAsNewError(ctx, SegmentRegenerationHighlightsWorkflow, state)
}
