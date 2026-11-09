//go:build integration

package segmentviews_test

import (
	"context"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/heatmaps"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestHeatmapSelectionIsPendingUntilItsOwnContributionPublishes(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	value := fixtureRecording(fixture.owner, 1, 30, "a")
	reference := publishValue(t, fixture.client, value)
	requireHeatmapCounts(t, fixture.client, reference, 0, 1)
	repository := heatmaps.New(fixture.client)
	require.NoError(t, repository.Prepare(t.Context(), reference))
	before := heatmapMetadata(t, fixture.client, fixture.owner, models.HeatmapRequest{})
	require.Equal(t, 1, before.Count)
	require.Zero(t, before.Pending)
	require.Len(t, before.Locations, 1)
	require.InDelta(t, 0.0006, before.Locations[0].Longitude, 1e-12)
	require.InDelta(t, 40, before.Locations[0].Latitude, 1e-12)
	require.InDeltaSlice(t, []float64{0, 40, 0.0012, 40}, []float64{*before.West, *before.South, *before.East, *before.North}, 1e-12)
	require.Equal(t, reference, publishValue(t, fixture.client, value))
	require.NoError(t, repository.Prepare(t.Context(), reference))
	require.Equal(t, before, heatmapMetadata(t, fixture.client, fixture.owner, models.HeatmapRequest{}))
	wrongHash, wrongOwner := reference, reference
	wrongHash.SHA256, wrongOwner.UserID = strings.Repeat("f", 64), uuid.New()
	require.NoError(t, repository.Prepare(t.Context(), wrongHash))
	require.NoError(t, repository.Prepare(t.Context(), wrongOwner))
	require.Equal(t, before, heatmapMetadata(t, fixture.client, fixture.owner, models.HeatmapRequest{}))
}

func TestHeatmapReadsUseOnlySavedFactsWhileSourcesAreLocked(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	reference := fixture.record(t, 1, 30, "a")
	repository := heatmaps.New(fixture.client)
	require.NoError(t, repository.Prepare(t.Context(), reference))
	before := heatmapMetadata(t, fixture.client, fixture.owner, models.HeatmapRequest{})
	pixels := heatmapTile(t, fixture.client, fixture.owner, models.HeatmapRequest{})
	locked, err := fixture.client.Tx(context.WithoutCancel(t.Context()))
	require.NoError(t, err)
	defer func() { require.NoError(t, locked.Rollback()) }()
	_, err = locked.ExecContext(t.Context(),
		"LOCK TABLE activities,recordings,recording_route_displays,route_parts,activity_samples IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	result, err := repository.Metadata(ctx, fixture.owner, models.HeatmapRequest{})
	require.NoError(t, err)
	require.Equal(t, before, result)
	tile, err := repository.Tile(ctx, fixture.owner, models.HeatmapTileRequest{})
	require.NoError(t, err)
	require.Equal(t, pixels, tile)
}

func TestHeatmapFiltersShareSavedOwnerSportAndInclusiveExclusiveDates(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	first := fixture.record(t, 1, 30, "a")
	secondValue := fixtureRecording(fixture.owner, 2, 30, "b")
	secondValue.Summary.Sport = activity.SportRoadRide
	second := publishValue(t, fixture.client, secondValue)
	third := fixture.record(t, 3, 30, "c")
	foreign := publish(t, fixture.client, teststorage.User(t, fixture.client), 1, 30, "d")
	repository := heatmaps.New(fixture.client)
	for _, reference := range []activity.Reference{first, second, foreign} {
		require.NoError(t, repository.Prepare(t.Context(), reference))
	}
	filter := models.HeatmapRequest{From: "2026-11-01T12:00:00Z", To: "2026-11-03T12:00:00Z"}
	result := heatmapMetadata(t, fixture.client, fixture.owner, filter)
	require.Equal(t, [2]int{2, 0}, [2]int{result.Count, result.Pending})
	filter.Sport = string(activity.SportRoadRide)
	require.Equal(t, 1, heatmapMetadata(t, fixture.client, fixture.owner, filter).Count)
	const frequentEmphasis = 100
	single := heatmapImage(t, requestedHeatmapTile(t, fixture.client, fixture.owner, models.HeatmapTileRequest{HeatmapRequest: filter, Emphasis: frequentEmphasis}))
	require.Equal(t, color.NRGBA{R: 73, G: 142, B: 232, A: 119}, single.At(256, 194))
	all := heatmapImage(t, requestedHeatmapTile(t, fixture.client, fixture.owner, models.HeatmapTileRequest{Emphasis: frequentEmphasis}))
	require.Equal(t, color.NRGBA{R: 53, G: 129, B: 229, A: 165}, all.At(256, 194))
	private := heatmapImage(t, heatmapTile(t, fixture.client, uuid.New(), models.HeatmapRequest{}))
	require.Equal(t, color.NRGBA{}, private.At(256, 194))
	requireHeatmapCounts(t, fixture.client, third, 2, 1)
	_, err := activities.NewRepository(fixture.client).Update(t.Context(), fixture.owner, models.UpdateActivityRequest{
		ID: second.ID, Body: models.ActivityPatch{Title: new("Cosmetic edit")},
	})
	require.NoError(t, err)
	require.Equal(t, 1, heatmapMetadata(t, fixture.client, fixture.owner, filter).Count)
}
