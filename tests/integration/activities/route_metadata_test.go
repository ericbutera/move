//go:build integration

package activities_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/stretchr/testify/require"
)

func TestSavedRouteReadsDoNotVisitSourcePartsOrObservations(t *testing.T) {
	t.Parallel()
	fixture := publishRouteDisplay(t, []int{3, 2})
	before := fixture.read(t)
	locked, err := fixture.client.Tx(context.WithoutCancel(t.Context()))
	require.NoError(t, err)
	defer func() { require.NoError(t, locked.Rollback()) }()
	_, err = locked.ExecContext(t.Context(), "LOCK TABLE route_parts,activity_samples IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	repository := activities.NewRepository(fixture.client)
	route, err := repository.RouteParts(ctx, fixture.reference.RecordingID)
	require.NoError(t, err)
	require.Equal(t, before, route)
	page, err := repository.FindPage(ctx, fixture.reference.UserID, models.ActivityListRequest{Page: 1, PerPage: 25})
	require.NoError(t, err)
	require.Len(t, page, 1)
	require.True(t, page[0].HasRoute)
}

func TestStoredDisplayMetadataUsesTheSameBoundsAsGo(t *testing.T) {
	t.Parallel()
	fixture := publishRouteDisplay(t, []int{2})
	for _, test := range []struct{ parts, points int }{
		{1, activity.MaxRouteDisplayPoints},
		{1, activity.MaxRouteDisplayPoints + 1},
		{activity.MaxRouteDisplayParts, 2},
		{activity.MaxRouteDisplayParts + 1, 2},
	} {
		_, err := fixture.client.ExecContext(t.Context(), `UPDATE recording_route_displays SET route=(
 SELECT ST_Multi(ST_Collect(line ORDER BY part)) FROM generate_series(1,$2::integer) part CROSS JOIN (
 SELECT ST_SetSRID(ST_MakeLine(ST_MakePoint(-82+point/1000000.0,35) ORDER BY point),4326) line
 FROM generate_series(1,$3::integer) point) lines) WHERE recording_id=$1`,
			fixture.reference.RecordingID, test.parts, test.points)
		require.NoError(t, err)
		result := fixture.read(t)
		expected := activity.NewRouteDisplay(test.parts, test.parts*test.points)
		require.Equal(t, expected.Status, result.Status)
		require.Equal(t, expected.UnavailableReason, result.UnavailableReason)
		if result.Status != "ready" {
			require.Empty(t, result.Parts)
		}
	}
}
