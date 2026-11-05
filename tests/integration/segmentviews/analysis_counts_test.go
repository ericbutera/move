//go:build integration

package segmentviews_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/database"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
)

func TestAnalysisUsesSavedCountsWithoutReadingEffortPoints(t *testing.T) {
	t.Parallel()

	_, fixture := newCountFixture(t)
	requireCountFacts(t, fixture)
	// Rematching replaces its count, rather than accumulating another traversal.
	require.NoError(t, segments.New(fixture.client).MatchDefinition(t.Context(), fixture.reference, fixture.segmentID))
	fixture.publishReadiness(t)
	require.NoError(t, segmentviews.New(fixture.client).CreateEffortViews(t.Context(), fixture.reference, fixture.segmentID))
	fixture.publishReadiness(t)
	holdEffortPointReads(t, fixture)
	first, last := readCountsAnalysis(t, fixture, 1), readCountsAnalysis(t, fixture, 2)
	require.Equal(t, 26, first.LapCount)
	require.Len(t, first.Laps, 25)
	require.Len(t, last.Laps, 1)
	require.Equal(t, 1, first.SegmentEffortCount)
	require.Equal(t, "ready", first.Status.EffortViews)
	require.Equal(t, "ready", first.SegmentEfforts[0].PlaybackStatus)
}

func TestAnalysisCountMigrationPreservesExistingPagesAndCompletion(t *testing.T) {
	t.Parallel()

	connection, fixture := newCountFixture(t)
	before := readCountsAnalysis(t, fixture, 2)
	provider, err := goose.NewProvider(goose.DialectPostgres, connection.SQLDB,
		os.DirFS("../../../internal/migration/migrations"))
	require.NoError(t, err)
	_, err = provider.ApplyVersion(t.Context(), 202611040009, false)
	require.NoError(t, err)
	_, err = provider.ApplyVersion(t.Context(), 202611040009, true)
	require.NoError(t, err)

	requireCountFacts(t, fixture)
	require.Equal(t, before, readCountsAnalysis(t, fixture, 2))
}

func TestUntimedEffortPublishesCompletedEmptyPlayback(t *testing.T) {
	t.Parallel()

	fixture := newSegmentHistory(t)
	definition := createDefinition(t, fixture.client, fixture.owner)
	value := fixtureRecording(fixture.owner, 1, 30, "a")
	value.Summary.StartedAt = nil
	for index := range value.Samples {
		value.Samples[index].Time = nil
	}
	reference := publishValue(t, fixture.client, value)
	require.NoError(t, segments.New(fixture.client).MatchDefinition(t.Context(), reference, definition.ID))
	require.NoError(t, segmentviews.New(fixture.client).CreateEffortViews(t.Context(), reference, definition.ID))
	publishMatchingSummary(t, fixture.client, reference)
	result := readCountsAnalysis(t, analysisFixture{
		client: fixture.client, reference: reference, segmentID: definition.ID,
	}, 1)
	require.Equal(t, 1, result.SegmentEffortCount)
	require.Equal(t, "empty", result.Status.EffortViews)
	require.Equal(t, "empty", result.SegmentEfforts[0].PlaybackStatus)
}

func newCountFixture(t *testing.T) (*database.Connection, analysisFixture) {
	t.Helper()

	connection := teststorage.Connection(t)
	client := connection.Client
	owner := teststorage.User(t, client)
	definition := createDefinition(t, client, owner)
	value := fixtureRecording(owner, 1, 30, "a")
	value.Laps = make([]activity.Lap, 26)
	reference := publishValue(t, client, value)
	require.NoError(t, segments.New(client).MatchDefinition(t.Context(), reference, definition.ID))
	require.NoError(t, segmentviews.New(client).CreateEffortViews(t.Context(), reference, definition.ID))
	require.NoError(t, activities.NewRepository(client).CreateClimbs(t.Context(), reference))
	publishMatchingSummary(t, client, reference)

	return connection, analysisFixture{client: client, reference: reference, segmentID: definition.ID}
}

func readCountsAnalysis(t *testing.T, fixture analysisFixture, lapPage int) models.ActivityAnalysis {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()

	result, err := activities.NewRepository(fixture.client).Analysis(ctx, fixture.reference.UserID,
		models.AnalysisRequest{ID: fixture.reference.ID, EffortPage: 1, LapPage: lapPage}, fixture.reference.RecordingID)
	require.NoError(t, err)

	return result
}

func holdEffortPointReads(t *testing.T, fixture analysisFixture) {
	t.Helper()

	locked, err := fixture.client.Tx(context.WithoutCancel(t.Context()))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, locked.Rollback()) })
	_, err = locked.ExecContext(t.Context(), "LOCK TABLE segment_effort_points IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)
}

func requireCountFacts(t *testing.T, fixture analysisFixture) {
	t.Helper()

	rows, err := fixture.client.QueryContext(t.Context(), `SELECT
 (SELECT lap_count FROM recordings WHERE id=$1),
 (SELECT effort_count FROM segment_match_results WHERE recording_id=$1),
 (SELECT climb_count FROM recording_climb_results WHERE recording_id=$1),
 (SELECT point_count FROM segment_effort_views WHERE recording_id=$1)`, fixture.reference.RecordingID)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	require.True(t, rows.Next())
	var counts [4]int
	require.NoError(t, rows.Scan(&counts[0], &counts[1], &counts[2], &counts[3]))
	require.Equal(t, [4]int{26, 1, 0, 4}, counts)
	require.NoError(t, rows.Err())
}
