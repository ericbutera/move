//go:build integration

package activities_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestClimbDisplayReadsOnlySavedGeometryAndMetadata(t *testing.T) {
	t.Parallel()
	fixture := newClimbFixture(t, 1)
	require.NoError(t, fixture.repository.CreateClimbs(t.Context(), fixture.reference))
	climb := fixture.analysis(t, 1).Climbs[0]
	requireClimbRouteCounts(t, fixture, climb.ID, []*int{new(1), new(4), new(1), new(4)})
	locked, err := fixture.client.Tx(context.WithoutCancel(t.Context()))
	require.NoError(t, err)
	defer func() { require.NoError(t, locked.Rollback()) }()
	_, err = locked.ExecContext(t.Context(), "LOCK TABLE route_parts,activity_samples IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	route, err := fixture.repository.ClimbRoute(ctx, fixture.reference.UserID,
		models.ClimbRouteRequest{ID: fixture.reference.ID, ClimbID: uuid.MustParse(climb.ID)})
	require.NoError(t, err)
	require.Equal(t, "ready", route.Status)
	require.Len(t, route.Parts[0].Points, 4)
}

func TestOversizedClimbMutationUpdatesSavedAvailability(t *testing.T) {
	t.Parallel()
	fixture := newClimbFixture(t, 1)
	require.NoError(t, fixture.repository.CreateClimbs(t.Context(), fixture.reference))
	climb := fixture.analysis(t, 1).Climbs[0]
	_, err := fixture.client.ExecContext(t.Context(), `UPDATE recording_climbs SET route=(
 SELECT ST_Multi(ST_SetSRID(ST_MakeLine(ST_MakePoint(-82+point/1000000.0,35) ORDER BY point),4326))
 FROM generate_series(1,$2::integer) point) WHERE id=$1`, climb.ID, activity.MaxRouteDisplayPoints+1)
	require.NoError(t, err)
	route := fixture.overlay(t, climb)
	require.Equal(t, "unavailable", route.Status)
	require.Equal(t, "point_limit", route.UnavailableReason)
	require.Empty(t, route.Parts)
	requireClimbRouteCounts(t, fixture, climb.ID, []*int{new(1), new(4), new(1), new(activity.MaxRouteDisplayPoints + 1)})
}

func requireClimbRouteCounts(t *testing.T, fixture analysisFixture, id string, expected []*int) {
	t.Helper()
	rows, err := fixture.client.QueryContext(t.Context(), `SELECT route_source_part_count,route_source_point_count,
 route_part_count,route_point_count FROM recording_climbs WHERE id=$1`, id)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	require.True(t, rows.Next())
	actual := make([]*int, 4)
	require.NoError(t, rows.Scan(&actual[0], &actual[1], &actual[2], &actual[3]))
	require.Equal(t, expected, actual)
	require.NoError(t, rows.Err())
}
