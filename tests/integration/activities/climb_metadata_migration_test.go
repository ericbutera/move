//go:build integration

package activities_test

import (
	"testing"

	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestClimbMetadataMigrationPreservesUnknownSourceSizesUntilRebuild(t *testing.T) {
	t.Parallel()
	connection := teststorage.Connection(t)
	fixture := newClimbFixtureWithClient(t, connection.Client, 1)
	require.NoError(t, fixture.repository.CreateClimbs(t.Context(), fixture.reference))
	climb := fixture.analysis(t, 1).Climbs[0]
	provider := routeMetadataMigration(t, connection)
	applyRouteMetadataMigration(t, provider, false)
	_, err := fixture.client.ExecContext(t.Context(), `UPDATE recording_climbs
 SET route_status='unavailable',route_unavailable_reason='point_limit',route=NULL WHERE id=$1`, climb.ID)
	require.NoError(t, err)
	applyRouteMetadataMigration(t, provider, true)
	require.Equal(t, "unavailable", fixture.overlay(t, climb).Status)
	requireClimbRouteCounts(t, fixture, climb.ID, []*int{nil, nil, new(0), new(0)})
	require.NoError(t, fixture.repository.CreateClimbs(t.Context(), fixture.reference))
	require.Equal(t, "ready", fixture.overlay(t, climb).Status)
	requireClimbRouteCounts(t, fixture, climb.ID, []*int{new(1), new(4), new(1), new(4)})
}
