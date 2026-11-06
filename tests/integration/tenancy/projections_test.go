//go:build integration

package tenancy_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/fitness"
	"github.com/ericbutera/move/internal/storage/heatmaps"
	"github.com/ericbutera/move/internal/storage/mapimages"
	"github.com/stretchr/testify/require"
)

func TestFitnessHeatmapsAndImagesKeepBothPopulatedTenantsIsolated(t *testing.T) {
	t.Parallel()
	fixture := newTenantPair(t)
	loads, maps := fitness.New(fixture.client), heatmaps.New(fixture.client)
	now := time.Date(2026, time.November, 2, 0, 0, 0, 0, time.UTC)
	request := models.FitnessRequest{StartDate: "2026-11-01", EndDate: "2026-11-02"}
	for _, tenant := range []tenantActivity{fixture.left, fixture.right} {
		reference := tenant.reference
		require.NoError(t, loads.SaveLoad(t.Context(), reference))
		require.NoError(t, loads.Publish(t.Context(), reference.UserID, now))
		require.NoError(t, maps.Prepare(t.Context(), reference))
		_, err := fixture.client.ExecContext(t.Context(), "INSERT INTO activity_map_images(activity_id,recording_id,theme,png) VALUES($1,$2,'light',$3)", reference.ID, reference.RecordingID, []byte(reference.UserID.String()))
		require.NoError(t, err)
		metadata, err := maps.Metadata(t.Context(), reference.UserID, models.HeatmapRequest{})
		require.NoError(t, err)
		require.Equal(t, 1, metadata.Count)
		history, err := loads.History(t.Context(), reference.UserID, request, now)
		require.NoError(t, err)
		require.Equal(t, 1, history.Points[0].ActivityCount)
	}
	images := mapimages.New(fixture.client, nil)
	data, err := images.Image(t.Context(), fixture.left.reference.UserID, fixture.left.reference.ID, "light")
	require.NoError(t, err)
	require.Equal(t, []byte(fixture.left.reference.UserID.String()), data)
	_, err = images.Image(t.Context(), fixture.right.reference.UserID, fixture.left.reference.ID, "light")
	require.Error(t, err)
	before, err := loads.History(t.Context(), fixture.right.reference.UserID, request, now)
	require.NoError(t, err)
	require.NoError(t, activities.NewRepository(fixture.client).Delete(t.Context(), fixture.left.reference.UserID, fixture.left.reference.ID))
	require.NoError(t, loads.Publish(t.Context(), fixture.left.reference.UserID, now))
	after, err := loads.History(t.Context(), fixture.right.reference.UserID, request, now)
	require.NoError(t, err)
	require.Equal(t, before, after)
	metadata, err := maps.Metadata(t.Context(), fixture.right.reference.UserID, models.HeatmapRequest{})
	require.NoError(t, err)
	require.Equal(t, 1, metadata.Count)
}

func TestForgedWorkerReferencesCannotPublishOrInvalidateAnotherTenant(t *testing.T) {
	t.Parallel()
	fixture := newTenantPair(t)
	forged := fixture.left.reference
	forged.UserID = fixture.right.reference.UserID
	require.NoError(t, fitness.New(fixture.client).SaveLoad(t.Context(), forged))
	require.NoError(t, heatmaps.New(fixture.client).Prepare(t.Context(), forged))
	metadata, err := heatmaps.New(fixture.client).Metadata(t.Context(), fixture.left.reference.UserID, models.HeatmapRequest{})
	require.NoError(t, err)
	require.Zero(t, metadata.Count)
	require.Equal(t, 1, metadata.Pending)
	count, err := fixture.client.ActivityLoad.Query().Count(t.Context())
	require.NoError(t, err)
	require.Zero(t, count)
}
