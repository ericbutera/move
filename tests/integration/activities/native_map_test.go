//go:build integration

package activities_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func assertNativeMap(t *testing.T, client *ent.Client, reference activity.Reference, analysis models.ActivityAnalysis) {
	t.Helper()
	repository := activities.NewRepository(client)
	result, err := repository.Map(t.Context(), reference.UserID, reference.ID)
	require.NoError(t, err)
	require.Equal(t, reference.RecordingID, result.RecordingID)
	require.Equal(t, "ready", result.Segments.Status)
	require.Equal(t, "ready", result.Climbs.Status)
	require.Len(t, result.Climbs.Overlays, analysis.ClimbCount)
	raw, decisions, err := recordings.New(client).DerivedInput(t.Context(), reference.UserID, reference.RecordingID)
	require.NoError(t, err)
	windows := map[uuid.UUID][][2]int{}
	for _, effort := range analysis.SegmentEfforts {
		windows[effort.SegmentID] = append(windows[effort.SegmentID], [2]int{effort.FirstSample, effort.LastSample})
	}
	require.Len(t, result.Segments.Overlays, len(windows))
	for _, overlay := range result.Segments.Overlays {
		expected, err := recording.WindowRoute(raw.Samples, decisions, windows[overlay.ID]...)
		require.NoError(t, err)
		require.Equal(t, len(windows[overlay.ID]), overlay.EffortCount)
		require.Equal(t, expected.Parts, overlay.Parts)
	}
	assertMapLayerBudget(t, client, reference)
}

func assertMapLayerBudget(t *testing.T, client *ent.Client, reference activity.Reference) {
	t.Helper()
	repository := activities.NewRepository(client)
	_, err := client.ExecContext(t.Context(), "UPDATE segment_match_results SET route_source_point_count=$2 WHERE recording_id=$1", reference.RecordingID, activity.MaxRouteDisplayPoints+1)
	require.NoError(t, err)
	require.NoError(t, repository.CreateMatchingSummaries(t.Context(), []activity.Reference{reference}))
	result, err := repository.Map(t.Context(), reference.UserID, reference.ID)
	require.NoError(t, err)
	require.Equal(t, "unavailable", result.Segments.Status)
	require.Equal(t, "point_limit", result.Segments.UnavailableReason)
	require.Empty(t, result.Segments.Overlays)
	require.Equal(t, "ready", result.Route.Status)
}
