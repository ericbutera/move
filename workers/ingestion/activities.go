// Package ingestion runs the shared ActivityImport workflow and its Temporal Activities.
package ingestion

import (
	"bytes"
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/archive"
	"github.com/ericbutera/move/internal/location"
	"github.com/ericbutera/move/internal/recording/loader"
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
	CreateSamples(context.Context, activity.Recording) (string, error)
	Draft(context.Context, activity.Import, string) (activity.Recording, error)
	SaveDetail(context.Context, activity.Import, string, activity.SourceMetadata) error
	SaveSummary(context.Context, activity.Import, string) error
	SaveRoute(context.Context, activity.Import, string) error
	SaveViews(context.Context, activity.Import, string) error
	Summary(context.Context, activity.Import, string) (activity.Recording, activity.Reference, error)
	FirstCoordinate(context.Context, activity.Import, activity.Reference) (recordings.Coordinate, bool, error)
}

type Summaries interface {
	SelectedReference(context.Context, uuid.UUID, uuid.UUID) (activity.Reference, error)
	Save(context.Context, activity.Recording, activity.Reference) error
	Resolve(context.Context, activity.Reference, string, string) error
	Get(context.Context, uuid.UUID, uuid.UUID) (activity.Saved, error)
}

type Geocoder interface {
	Reverse(context.Context, float64, float64) (string, error)
}

type Activities struct {
	ReprocessHistory UserReprocessHistory
	Readiness        MatchingSummaryOutputs
	Achievements     AchievementOutputs
	HeartRateZones   HeartRateZoneOutputs
	Climbs           ClimbOutputs
	Previews         PreviewProjection
	Heatmap          RouteProjection
	SegmentViews     SegmentViews
	Mutations        ActivityMutations
	Replacements     ReplacementOutputs
	Failures         AnalysisFailures
	Segments         SegmentOutputs
	Uploads          UploadHistory
	Archives         *archive.Extractor
	Objects          Objects
	Recordings       Recordings
	Summaries        Summaries
	Geocoder         Geocoder
}

type parser = loader.Parser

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

	selected, err := steps.Summaries.SelectedReference(ctx, reference.UserID, reference.ID)
	if errors.Is(err, activity.ErrNotFound) {
		err = activity.ErrInvalidReference
	}

	return selected, contentError(err)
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
	if errors.Is(err, archive.ErrInvalidArchive) || errors.Is(err, activity.ErrArchivePayloadTooLarge) {
		return sdktemporal.NewNonRetryableApplicationError(boundedMessage(err), "InvalidArchive", nil)
	}

	if errors.Is(err, activity.ErrInvalidRecording) || errors.Is(err, activity.ErrInvalidReference) {
		return sdktemporal.NewNonRetryableApplicationError(boundedMessage(err), "InvalidRecording", nil)
	}

	return err
}

func (steps *Activities) decode(ctx context.Context, source activity.Import,
	decode parser,
) (activity.Recording, error) {
	data, err := steps.Objects.ReadRawActivity(ctx, source)
	if err != nil {
		return activity.Recording{}, contentError(err)
	}

	result, err := decode(bytes.NewReader(data), source)
	if err != nil {
		return activity.Recording{}, contentError(err)
	}

	return result, nil
}

// Content diagnostics can scale with a malformed input; keep failure payloads small too.
func boundedMessage(err error) string {
	message := err.Error()
	if len(message) > 1024 {
		return message[:1024]
	}

	return message
}
