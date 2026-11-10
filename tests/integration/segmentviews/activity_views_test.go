//go:build integration

package segmentviews_test

import (
	"fmt"
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/database"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/stretchr/testify/require"
)

func TestActivityStagesReadSourceOnceAcrossDefinitionPages(t *testing.T) {
	t.Parallel()
	connection := teststorage.Connection(t)
	client := connection.Client
	owner := teststorage.User(t, client)
	reference := publish(t, client, owner, 1, 30, "a")
	for index := range 26 {
		createDefinitionWithHash(t, client, owner, fmt.Sprintf("%064x", index+1))
	}
	measured, reads := countSourceReads(connection)
	steps := ingestion.Activities{Readiness: activities.NewRepository(measured), Segments: segments.New(measured), SegmentViews: segmentviews.New(measured)}
	require.NoError(t, steps.CreateActivityEffortViews(t.Context(), reference))
	require.NoError(t, steps.CreateMatchingSummaries(t.Context(), []activity.Reference{reference}))
	require.Equal(t, sourceReads{}, *reads, "unmatched recording needs no source scan")
	for range 2 {
		*reads = sourceReads{}
		require.NoError(t, steps.MatchActivitySegments(t.Context(), reference))
		require.NoError(t, steps.CreateMatchingSummaries(t.Context(), []activity.Reference{reference}))
		require.Equal(t, sourceReads{Samples: 1, Decisions: 1, DefinitionPoints: 26}, *reads)
		*reads = sourceReads{}
		require.NoError(t, steps.CreateActivityEffortViews(t.Context(), reference))
		require.NoError(t, steps.CreateMatchingSummaries(t.Context(), []activity.Reference{reference}))
		require.Equal(t, sourceReads{Samples: 1, Decisions: 1}, *reads)
		requireActivityViewCounts(t, client, reference, [3]int{26, 26, 104})
	}
}

func TestActivityViewsKeepTargetedRebuildsScoped(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	reference := fixture.record(t, 1, 30, "a")
	first, second := fixture.segment(t, "d", reference), fixture.segment(t, "e", reference)
	before := fixture.comparison(t, second)
	matches, views := segments.New(fixture.client), segmentviews.New(fixture.client)
	require.NoError(t, matches.MatchDefinition(t.Context(), reference, first))
	requireActivityViewCounts(t, fixture.client, reference, [3]int{2, 1, 4})
	require.NoError(t, views.CreateActivityEffortViews(t.Context(), reference))
	requireActivityViewCounts(t, fixture.client, reference, [3]int{2, 2, 8})
	require.NoError(t, matches.MatchDefinition(t.Context(), reference, first))
	require.NoError(t, views.CreateEffortViews(t.Context(), reference, first))
	requireActivityViewCounts(t, fixture.client, reference, [3]int{2, 2, 8})
	require.Equal(t, before, fixture.comparison(t, second))
}

type sourceReads struct {
	Samples, Decisions, DefinitionPoints int
}

// Ent's supported debug driver observes the real SQL, including queries inside transactions.
// Keep this instrumentation in integration tests; do not introduce production counters or caches.
func countSourceReads(connection *database.Connection) (*ent.Client, *sourceReads) {
	reads := &sourceReads{}
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, connection.SQLDB)),
		ent.Debug(), ent.Log(func(values ...any) {
			query := fmt.Sprint(values...)
			if strings.Contains(query, "FROM segment_points WHERE segment_id=") {
				reads.DefinitionPoints++
			}
			if strings.Contains(query, "SELECT recorded_at, recorded_at_ns, ST_Y(position)") {
				reads.Samples++
			}
			if strings.Contains(query, "SELECT sample_no,part_no,gps_accepted,continuity_reason") {
				reads.Decisions++
			}
		}))
	return client, reads
}

func requireActivityViewCounts(t *testing.T, client *ent.Client, reference activity.Reference, expected [3]int) {
	t.Helper()
	rows, err := client.QueryContext(t.Context(), `SELECT
 (SELECT count(*) FROM segment_efforts WHERE recording_id=$1),
 count(*), COALESCE(sum(point_count),0)
 FROM segment_effort_views WHERE recording_id=$1`, reference.RecordingID)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	require.True(t, rows.Next())
	var actual [3]int
	require.NoError(t, rows.Scan(&actual[0], &actual[1], &actual[2]))
	require.NoError(t, rows.Err())
	require.Equal(t, expected, actual)
}
