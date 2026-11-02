package ingestion

import (
	"context"
	"io"
	"path"

	"github.com/ericbutera/move/internal/activity"
	stravarecording "github.com/ericbutera/move/internal/integrations/strava/recording"
	"github.com/ericbutera/move/internal/recording/fit"
	"github.com/ericbutera/move/internal/recording/gpx"
	"github.com/ericbutera/move/internal/recording/tcx"
)

// CreateActivitySamples decodes once and persists native observations without derived totals or a public selection.
func (steps *Activities) CreateActivitySamples(ctx context.Context, source activity.Import) (string, error) {
	decode, err := sampleDecoder(ctx, path.Ext(source.RawActivity))
	if err != nil {
		return "", contentError(err)
	}

	return steps.createSamples(ctx, source, decode)
}

func (steps *Activities) createSamples(ctx context.Context, source activity.Import, decode parser) (string, error) {
	value, err := steps.decode(ctx, source, decode)
	if err != nil {
		return "", err
	}

	id, err := steps.Recordings.CreateSamples(ctx, value)

	return id, contentError(err)
}

func sampleDecoder(ctx context.Context, extension string) (parser, error) {
	switch extension {
	case activity.ExtensionFIT:
		return func(reader io.Reader, source activity.Import) (activity.Recording, error) {
			return fit.DecodeSamples(ctx, reader, source)
		}, nil
	case activity.ExtensionGPX:
		return gpx.DecodeSamples, nil
	case activity.ExtensionTCX:
		return tcx.DecodeSamples, nil
	case activity.ExtensionJSON:
		return stravarecording.Decode, nil
	default:
		return nil, activity.ErrInvalidRecording
	}
}

// CreateActivityDetail uses the first retained source's metadata, including across overlapping imports.
func (steps *Activities) CreateActivityDetail(ctx context.Context, source activity.Import, id string) error {
	value, err := steps.Recordings.Draft(ctx, source, id)
	if err != nil {
		return contentError(err)
	}

	var metadata activity.SourceMetadata
	if value.Source.Metadata != nil {
		metadata, err = steps.Objects.ReadMetadata(ctx, activity.Import(value.Source))
		if err != nil {
			return contentError(err)
		}
	}

	return contentError(steps.Recordings.SaveDetail(ctx, source, id, metadata))
}

func (steps *Activities) CreateActivitySummary(ctx context.Context, source activity.Import, id string) error {
	return contentError(steps.Recordings.SaveSummary(ctx, source, id))
}

func (steps *Activities) CreateActivityRoute(ctx context.Context, source activity.Import, id string) error {
	return contentError(steps.Recordings.SaveRoute(ctx, source, id))
}
