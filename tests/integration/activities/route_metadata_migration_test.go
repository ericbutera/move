//go:build integration

package activities_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/database"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
)

func TestRouteMetadataMigrationPreservesLegacyOversizedDisplays(t *testing.T) {
	t.Parallel()
	for _, column := range []string{"route", "display_route"} {
		t.Run(column, func(t *testing.T) {
			t.Parallel()
			connection := teststorage.Connection(t)
			fixture := publishRouteDisplayWithClient(t, connection.Client, []int{3, 2})
			provider := routeMetadataMigration(t, connection)
			applyRouteMetadataMigration(t, provider, false)
			// Fixed test columns represent oversized source and display geometry.
			_, err := fixture.client.ExecContext(t.Context(), fmt.Sprintf(`UPDATE route_parts SET %s=(
 SELECT ST_SetSRID(ST_MakeLine(ST_MakePoint(-82+point/1000000.0,35) ORDER BY point),4326)
 FROM generate_series(1,100001) point) WHERE recording_id=$1
 AND part_no=(SELECT min(part_no) FROM route_parts WHERE recording_id=$1)`, column), fixture.reference.RecordingID)
			require.NoError(t, err)
			applyRouteMetadataMigration(t, provider, true)
			result := fixture.read(t)
			require.Equal(t, "unavailable", result.Status)
			require.Equal(t, "point_limit", result.UnavailableReason)
			require.Equal(t, column == "display_route", result.Simplified)
			require.Empty(t, result.Parts)
		})
	}
}

func TestRouteMetadataMigrationPreservesCompletedDisplays(t *testing.T) {
	t.Parallel()
	for _, counts := range [][]int{nil, {3, 2}, {activity.MaxRouteDisplayPoints, 2}} {
		t.Run(fmt.Sprint(counts), func(t *testing.T) {
			t.Parallel()
			connection := teststorage.Connection(t)
			fixture := publishRouteDisplayWithClient(t, connection.Client, counts)
			before := fixture.read(t)
			provider := routeMetadataMigration(t, connection)
			applyRouteMetadataMigration(t, provider, false)
			applyRouteMetadataMigration(t, provider, true)
			require.Equal(t, before, fixture.read(t))
		})
	}
}

func routeMetadataMigration(t *testing.T, connection *database.Connection) *goose.Provider {
	t.Helper()
	provider, err := goose.NewProvider(goose.DialectPostgres, connection.SQLDB,
		os.DirFS("../../../internal/migration/migrations"))
	require.NoError(t, err)
	return provider
}

func applyRouteMetadataMigration(t *testing.T, provider *goose.Provider, up bool) {
	t.Helper()
	_, err := provider.ApplyVersion(t.Context(), 202611050001, up)
	require.NoError(t, err)
}
