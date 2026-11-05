//go:build integration

package segmentviews_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/heatmaps"
	"github.com/ericbutera/move/internal/storage/recordings"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestHeatmapSportChangesResetOnlyTheChangedContribution(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	first, second := fixture.record(t, 1, 30, "a"), fixture.record(t, 2, 30, "b")
	repository := heatmaps.New(fixture.client)
	for _, reference := range []activity.Reference{first, second} {
		require.NoError(t, repository.Prepare(t.Context(), reference))
	}
	summaries := activities.NewRepository(fixture.client)
	_, err := summaries.Update(t.Context(), fixture.owner, models.UpdateActivityRequest{
		ID: first.ID, Body: models.ActivityPatch{Sport: new(models.SportFilter(activity.SportVirtualRide))},
	})
	require.NoError(t, err)
	require.NoError(t, repository.Prepare(t.Context(), first))
	requireHeatmapCounts(t, fixture.client, first, 1, 0)
	_, err = summaries.Update(t.Context(), fixture.owner, models.UpdateActivityRequest{
		ID: first.ID, Body: models.ActivityPatch{Sport: new(models.SportFilter(activity.SportRoadRide))},
	})
	require.NoError(t, err)
	requireHeatmapCounts(t, fixture.client, first, 1, 1)
	require.NoError(t, repository.Prepare(t.Context(), first))
	requireHeatmapCounts(t, fixture.client, first, 2, 0)
	require.NoError(t, summaries.Delete(t.Context(), fixture.owner, first.ID))
	require.NoError(t, repository.Prepare(t.Context(), first))
	requireHeatmapCounts(t, fixture.client, second, 1, 0)
}

func TestHeatmapReplacementCannotServeOrRestoreOldGeometry(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	value := fixtureRecording(fixture.owner, 1, 30, "a")
	reference := publishValue(t, fixture.client, value)
	projections := heatmaps.New(fixture.client)
	require.NoError(t, projections.Prepare(t.Context(), reference))
	value.SnapshotID = uuid.New()
	for index := range value.Samples {
		value.Samples[index].Latitude = new(41.0)
	}
	saved, replacement := teststorage.CompleteRecording(t, recordings.New(fixture.client), value)
	repository := activities.NewRepository(fixture.client)
	require.NoError(t, repository.Replace(t.Context(), saved, replacement, reference))
	requireHeatmapCounts(t, fixture.client, replacement, 0, 1)
	require.NoError(t, projections.Prepare(t.Context(), reference))
	requireHeatmapCounts(t, fixture.client, replacement, 0, 1)
	require.NoError(t, projections.Prepare(t.Context(), replacement))
	metadata := heatmapMetadata(t, fixture.client, fixture.owner, models.HeatmapRequest{})
	require.Equal(t, new(41.0), metadata.North)
	requireHeatmapCounts(t, fixture.client, replacement, 1, 0)
}

func TestHeatmapProviderUpdateInitializesTheNewSelection(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	value := fixtureRecording(fixture.owner, 1, 30, "a")
	value.Source.Source, value.Source.SourceID = "strava", "123"
	first := publishValue(t, fixture.client, value)
	repository := heatmaps.New(fixture.client)
	require.NoError(t, repository.Prepare(t.Context(), first))
	updated := fixtureRecording(fixture.owner, 2, 30, "b")
	updated.Source.Source, updated.Source.SourceID = "strava", "123"
	second := publishValue(t, fixture.client, updated)
	require.Equal(t, first.ID, second.ID)
	require.NotEqual(t, first.RecordingID, second.RecordingID)
	requireHeatmapCounts(t, fixture.client, second, 0, 1)
	require.NoError(t, repository.Prepare(t.Context(), first))
	requireHeatmapCounts(t, fixture.client, second, 0, 1)
	require.NoError(t, repository.Prepare(t.Context(), second))
}
