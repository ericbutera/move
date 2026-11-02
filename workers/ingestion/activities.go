// Package ingestion runs the shared ActivityImport workflow and its Temporal Activities.
package ingestion

import (
	"bytes"
	"context"
	"errors"
	"io"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/archive"
	"github.com/ericbutera/move/internal/location"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/recording/fit"
	"github.com/ericbutera/move/internal/recording/gpx"
	"github.com/ericbutera/move/internal/recording/tcx"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/google/uuid"
	sdktemporal "go.temporal.io/sdk/temporal"
)

// Objects reads immutable source files.
type Objects interface {
	ReadRawActivity(context.Context, activity.Import) ([]byte, error)
	ReadMetadata(context.Context, activity.Import) (activity.SourceMetadata, error)
}

type Recordings interface {
	Publish(context.Context, activity.Recording) (string, error)
	Summary(context.Context, activity.Import, string) (activity.Recording, activity.Reference, error)
	FirstCoordinate(context.Context, activity.Import, activity.Reference) (recordings.Coordinate, bool, error)
}

type Summaries interface {
	Save(context.Context, activity.Recording, activity.Reference) error
	Resolve(context.Context, activity.Reference, string, string) error
	Get(context.Context, uuid.UUID, uuid.UUID) (activity.Saved, error)
}

type Geocoder interface {
	Reverse(context.Context, float64, float64) (string, error)
}

type Activities struct {
	Archives   *archive.Extractor
	Objects    Objects
	Recordings Recordings
	Summaries  Summaries
	Geocoder   Geocoder
}

type parser func(io.Reader, activity.Import) (activity.Recording, error)

func (steps *Activities) load(ctx context.Context, source activity.Import, decode parser) (string, error) {
	data, err := steps.Objects.ReadRawActivity(ctx, source)
	if err != nil {
		return "", contentError(err)
	}

	result, err := decode(bytes.NewReader(data), source)
	if err != nil {
		return "", contentError(err)
	}

	if source.Metadata != nil {
		metadata, err := steps.Objects.ReadMetadata(ctx, source)
		if err != nil {
			return "", contentError(err)
		}

		recording.Enrich(&result, metadata)
	}

	id, err := steps.Recordings.Publish(ctx, result)

	return id, contentError(err)
}

func (steps *Activities) LoadFIT(ctx context.Context, source activity.Import) (string, error) {
	return steps.load(ctx, source, func(reader io.Reader, source activity.Import) (activity.Recording, error) {
		return fit.Decode(ctx, reader, source)
	})
}

func (steps *Activities) LoadGPX(ctx context.Context, source activity.Import) (string, error) {
	return steps.load(ctx, source, gpx.Decode)
}

func (steps *Activities) LoadTCX(ctx context.Context, source activity.Import) (string, error) {
	return steps.load(ctx, source, tcx.Decode)
}

func (steps *Activities) SaveActivity(ctx context.Context,
	source activity.Import,
	recordingID string) (activity.Reference,
	error,
) {
	recording, reference, err := steps.Recordings.Summary(ctx, source, recordingID)
	if err != nil {
		return activity.Reference{}, contentError(err)
	}

	if err := steps.Summaries.Save(ctx, recording, reference); err != nil {
		return activity.Reference{}, err
	}

	return reference, nil
}

// ResolveLocation runs after saving; unknown/indoor/virtual place requires no network call.
func (steps *Activities) ResolveLocation(ctx context.Context,
	source activity.Import,
	reference activity.Reference,
) error {
	recording, verified, err := steps.Recordings.Summary(ctx, source, reference.RecordingID.String())
	if err != nil {
		return contentError(err)
	}

	if verified != reference {
		return contentError(activity.ErrInvalidReference)
	}

	summary := recording.Summary
	if summary.LocationName != nil || isTrue(summary.Context.Indoor) || isTrue(summary.Context.Virtual) {
		return nil
	}

	current, err := steps.Summaries.Get(ctx, source.UserID, reference.ID)
	if err != nil {
		return err
	}

	if current.LocationName != nil {
		return nil
	}

	coordinate, found, err := steps.Recordings.FirstCoordinate(ctx, source, reference)
	if err != nil {
		return err
	}

	if !found {
		return nil
	}

	name, err := steps.Geocoder.Reverse(ctx, coordinate.Latitude, coordinate.Longitude)
	if err != nil {
		return err
	}

	if name == "" {
		return nil
	}

	return steps.Summaries.Resolve(ctx, reference, name, location.Provenance)
}

func isTrue(value *bool) bool { return value != nil && *value }

func contentError(err error) error {
	if errors.Is(err, archive.ErrInvalidArchive) {
		return sdktemporal.NewNonRetryableApplicationError(err.Error(), "InvalidArchive", err)
	}

	if errors.Is(err, activity.ErrInvalidRecording) || errors.Is(err, activity.ErrInvalidReference) {
		return sdktemporal.NewNonRetryableApplicationError(err.Error(), "InvalidRecording", err)
	}

	return err
}
