package ingestion

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
)

type RouteProjection interface {
	Prepare(context.Context, activity.Reference) error
}

type PreviewProjection interface {
	RouteProjection
	Ready(context.Context, activity.Reference) (bool, error)
}

func (steps *Activities) CreatePreviewImage(ctx context.Context, reference activity.Reference) error {
	ready, err := steps.Previews.Ready(ctx, reference)
	if err != nil || ready {
		return err
	}

	return steps.Previews.Prepare(ctx, reference)
}

func (steps *Activities) RebuildPreviewImage(ctx context.Context, reference activity.Reference) error {
	return steps.Previews.Prepare(ctx, reference)
}

func (steps *Activities) CreateHeatmapContribution(ctx context.Context, reference activity.Reference) error {
	return steps.Heatmap.Prepare(ctx, reference)
}
