package workflows

import (
	"errors"
	"fmt"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"go.temporal.io/sdk/workflow"
)

const (
	RebuildMapsWorkflow = "maps.rebuild"
	mapRebuildPageSize  = 25
)

var errMapOutputs = errors.New("saved map outputs could not be rebuilt; retry the affected activities")

// RebuildMaps keeps failed outputs independent and reports partial failure after all pages settle.
func RebuildMaps(ctx workflow.Context, owner, after uuid.UUID, failures int) error {
	ctx = analysisOptions(ctx)

	var references []activity.Reference
	if err := workflow.ExecuteActivity(ctx, ListSegmentActivities, owner, after).Get(ctx, &references); err != nil {
		return err
	}

	failed, err := rebuildMapPage(ctx, references)
	if err != nil {
		return err
	}

	failures += failed
	if len(references) == mapRebuildPageSize {
		return workflow.NewContinueAsNewError(ctx, RebuildMaps, owner, references[len(references)-1].ID, failures)
	}

	if failures > 0 {
		return fmt.Errorf("%d %w", failures, errMapOutputs)
	}

	return nil
}

type mapOutput struct {
	reference activity.Reference
	heatmap   workflow.Future
	preview   workflow.Future
}

func rebuildMapPage(ctx workflow.Context, references []activity.Reference) (int, error) {
	outputs := make([]mapOutput, 0, len(references))
	for _, reference := range references {
		outputs = append(outputs, mapOutput{reference: reference, heatmap: workflow.ExecuteActivity(ctx, CreateHeatmapContribution, reference), preview: previewActivity(ctx, RebuildPreviewImage, reference)})
	}

	failures := 0

	for _, output := range outputs {
		for _, result := range []struct {
			name   string
			future workflow.Future
		}{{CreateHeatmapContribution, output.heatmap}, {CreatePreviewImage, output.preview}} {
			err := result.future.Get(ctx, nil)
			if ctx.Err() != nil {
				return failures, ctx.Err()
			}

			if err != nil {
				failures++

				workflow.GetLogger(ctx).Error("Saved map output failed", "activity_id", output.reference.ID.String(), "stage", result.name, "error", err)
			}
		}
	}

	return failures, nil
}
