package ingestion

import (
	"context"
	"io"

	"github.com/ericbutera/move/internal/activity"
	stravarecording "github.com/ericbutera/move/internal/integrations/strava/recording"
	"github.com/ericbutera/move/internal/recording/fit"
	"github.com/ericbutera/move/internal/recording/gpx"
	"github.com/ericbutera/move/internal/recording/tcx"
)

// LoadFIT exists only to replay pre-staging workflow histories.
// They call the same output implementations as new workflows.
func (steps *Activities) LoadFIT(ctx context.Context, source activity.Import) (string, error) {
	return steps.loadLegacy(ctx, source, func(reader io.Reader, source activity.Import) (activity.Recording, error) {
		return fit.DecodeSamples(ctx, reader, source)
	})
}

func (steps *Activities) LoadGPX(ctx context.Context, source activity.Import) (string, error) {
	return steps.loadLegacy(ctx, source, gpx.DecodeSamples)
}

func (steps *Activities) LoadTCX(ctx context.Context, source activity.Import) (string, error) {
	return steps.loadLegacy(ctx, source, tcx.DecodeSamples)
}

func (steps *Activities) LoadJSON(ctx context.Context, source activity.Import) (string, error) {
	return steps.loadLegacy(ctx, source, stravarecording.Decode)
}

func (steps *Activities) loadLegacy(ctx context.Context, source activity.Import, decode parser) (string, error) {
	id, err := steps.createSamples(ctx, source, decode)
	if err != nil {
		return "", err
	}

	for _, create := range []func(context.Context, activity.Import, string) error{
		steps.CreateActivityDetail, steps.CreateActivitySummary, steps.CreateActivityRoute,
	} {
		if err := create(ctx, source, id); err != nil {
			return "", err
		}
	}

	return id, nil
}
