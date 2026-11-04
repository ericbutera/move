//go:build integration

package segmentviews_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestEffortTelemetryRoundTripsFramesSourceIndexesAndTiming(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	reference := fixture.telemetryRecording(t)
	definition := fixture.segment(t, "d", reference)
	before := fixture.comparison(t, definition)
	require.Len(t, before.Points, 4)
	require.Equal(t, segment.EffortPoint{
		SampleNo: new(0), Break: true, Latitude: 40, Longitude: 0,
		HeartRateBPM: new(125.0), CadenceRPM: new(0.0), PowerW: new(0.0), ElevationM: new(15.0),
	}, before.Points[0])
	require.Equal(t, new(6), before.Points[3].SampleNo)
	require.Equal(t, 30.000000123, before.Points[3].ElapsedSeconds)
	require.Equal(t, 1.0, before.Points[3].Progress)
	require.Nil(t, before.Points[1].HeartRateBPM)
	require.NoError(t, segmentviews.New(fixture.client).CreateEffortViews(t.Context(), reference, definition))
	require.Equal(t, before, fixture.comparison(t, definition), "retry replaces the complete projection")
}

func TestEffortViewPublicationRejectsWrongSelectionAndChecksum(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	reference := fixture.record(t, 1, 30, "a")
	definition := fixture.segment(t, "d", reference)
	before := fixture.comparison(t, definition)
	views := segmentviews.New(fixture.client)
	for _, stale := range []activity.Reference{
		{ID: reference.ID, UserID: uuid.New(), RecordingID: reference.RecordingID, SHA256: reference.SHA256},
		{ID: reference.ID, UserID: reference.UserID, RecordingID: reference.RecordingID, SHA256: strings.Repeat("b", 64)},
	} {
		require.NoError(t, views.CreateEffortViews(t.Context(), stale, definition))
		require.NoError(t, views.CreateActivityEffortViews(t.Context(), stale))
		require.Equal(t, before, fixture.comparison(t, definition))
	}
	mutateSource(t, fixture.client, reference, "replace")
	require.NoError(t, views.CreateEffortViews(t.Context(), reference, definition))
	require.NoError(t, views.CreateActivityEffortViews(t.Context(), reference))
	requireClearedRecording(t, fixture.client, reference.RecordingID)
}

func TestEffortViewPublicationDoesNotWaitForOtherSegmentHistory(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	reference := fixture.record(t, 1, 20, "a")
	other := fixture.record(t, 2, 30, "b")
	definition := fixture.segment(t, "d", reference, other)
	efforts := fixture.efforts(t, definition)
	holdSegmentResultLocks(t, fixture.client, definition, efforts[1].ID)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	require.NoError(t, segmentviews.New(fixture.client).CreateEffortViews(ctx, reference, definition))
	require.NoError(t, segmentviews.New(fixture.client).CreateActivityEffortViews(ctx, reference))
	require.Equal(t, efforts, fixture.efforts(t, definition))
}

func (fixture segmentHistory) comparison(t *testing.T, definition uuid.UUID) segment.Attempt {
	t.Helper()
	efforts := fixture.efforts(t, definition)
	require.Len(t, efforts, 1)
	result, err := segmentviews.New(fixture.client).Comparison(t.Context(), fixture.owner,
		models.SegmentComparisonRequest{ID: definition, Efforts: efforts[0].ID.String()})
	require.NoError(t, err)
	require.Len(t, result.Efforts, 1)
	return result.Efforts[0]
}

func (fixture segmentHistory) telemetryRecording(t *testing.T) activity.Reference {
	t.Helper()

	return fixture.telemetryElevation(t, []*float64{new(15.0), new(15.0), new(15.0), new(15.0)})
}

func (fixture segmentHistory) telemetryElevation(t *testing.T, heights []*float64) activity.Reference {
	t.Helper()
	value := recording.New(activity.Import{
		UserID: fixture.owner, SHA256: strings.Repeat("a", 64), RawActivity: "file:///telemetry.fit",
	})
	start := time.Date(2026, time.November, 4, 12, 0, 0, 999, time.UTC)
	value.Summary = activity.Summary{
		Title: "Telemetry fixture", Sport: activity.SportMountainBike,
		StartedAt: &start, Context: activity.Context{Outdoor: new(true)},
	}
	for index := range 4 {
		instant := start.Add(time.Duration(index)*10*time.Second + time.Duration(index)*41*time.Nanosecond)
		value.Samples = append(value.Samples, activity.Sample{
			Time: &instant, Latitude: new(40.0), Longitude: new(float64(index) * 0.0004),
			Distance: new(float64(index) * 34.1), Speed: new(100.0),
		}, activity.Sample{Time: &instant, Cadence: new(0.0), Power: new(0.0), Elevation: heights[index]})
	}
	value.Samples[1].HeartRate = new(125.0)
	saved, reference := teststorage.CompleteRecording(t, recordings.New(fixture.client), value)
	require.NoError(t, activities.NewRepository(fixture.client).Save(t.Context(), saved, reference))
	return reference
}
