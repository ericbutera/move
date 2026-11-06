//go:build integration

package segmentviews_test

import (
	"testing"

	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestEffortSortIndexesCoverScopeDirectionsNullPlacementAndStableIDs(t *testing.T) {
	t.Parallel()

	connection := teststorage.Connection(t)
	for _, index := range []struct{ name, columns string }{
		{"segment_efforts_owner_recent", "segment_id, user_pid, started_at DESC NULLS LAST, started_at_ns DESC, id"},
		{"segment_standings_owner_fastest", "segment_id, user_pid, rank, started_at, started_at_ns, effort_id"},
		{"segment_awards_owner_recent", "segment_id, user_pid, started_at DESC NULLS LAST, started_at_ns DESC, effort_id"},
		{"segment_overall_standings_rank", "segment_id, rank, effort_id"},
		{"segment_global_efforts_order", "segment_id, duration_seconds, started_at, started_at_ns, effort_id"},
	} {
		var definition string
		err := connection.SQLDB.QueryRowContext(t.Context(), "SELECT indexdef FROM pg_indexes WHERE schemaname=current_schema() AND indexname=$1", index.name).Scan(&definition)
		require.NoError(t, err)
		require.Contains(t, definition, "("+index.columns+")")
	}
}
