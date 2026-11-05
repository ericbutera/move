//go:build integration

package segmentviews_test

import (
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	"github.com/stretchr/testify/require"
)

func TestEffortElevationRoundTripsSavedSurfacesAndRetry(t *testing.T) {
	t.Parallel()

	fixture := newSegmentHistory(t)
	reference := fixture.telemetryElevation(t, []*float64{new(0.0), new(10.0), new(5.0), new(15.0)})
	definition := fixture.segment(t, "d", reference)
	before := fixture.comparison(t, definition)
	require.Equal(t, new(20.0), before.AscentM)
	require.InDelta(t, 1500/before.DistanceM, *before.AverageGradePercent, 1e-9)
	require.Equal(t, before.AscentM, fixture.efforts(t, definition)[0].AscentM)

	analysis, err := activities.NewRepository(fixture.client).Analysis(t.Context(), fixture.owner,
		models.AnalysisRequest{SessionPage: 1, ID: reference.ID, EffortPage: 1, LapPage: 1}, reference.RecordingID)
	require.NoError(t, err)
	require.Len(t, analysis.SegmentEfforts, 1)
	require.Equal(t, before.AscentM, analysis.SegmentEfforts[0].AscentM)
	require.Equal(t, before.AverageGradePercent, analysis.SegmentEfforts[0].AverageGradePercent)

	require.NoError(t, segments.New(fixture.client).MatchActivity(t.Context(), reference))
	views := segmentviews.New(fixture.client)
	require.NoError(t, views.CreateEffortViews(t.Context(), reference, definition))
	fixture.refresh(t, definition)
	require.Equal(t, before, fixture.comparison(t, definition))
	mutateSource(t, fixture.client, reference, "replace")
	require.Empty(t, fixture.efforts(t, definition))
}

func TestEffortElevationKeepsMissingDistinctFromFlat(t *testing.T) {
	t.Parallel()

	for name, height := range map[string]*float64{"flat": new(0.0), "missing": nil} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fixture := newSegmentHistory(t)
			reference := fixture.telemetryElevation(t, []*float64{new(0.0), height, new(0.0), new(0.0)})
			definition := fixture.segment(t, "d", reference)
			effort := fixture.comparison(t, definition)
			require.Equal(t, height, effort.AscentM)
			require.Equal(t, height, effort.AverageGradePercent)
		})
	}
}
