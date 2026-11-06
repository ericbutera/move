//go:build integration

package segmentviews_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestAwardPublicationDoesNotReadActivityOrRecordingTables(t *testing.T) {
	t.Parallel()

	fixture := newSegmentHistory(t)
	reference := fixture.record(t, 1, 30, "a")
	definition := fixture.segment(t, "d", reference)
	before := readAwardFacts(t, fixture.client, definition)
	require.Equal(t, []savedAward{{
		ActivityID: reference.ID, RecordingID: reference.RecordingID, SegmentID: definition, Owner: reference.UserID,
		StartedAt: time.Date(2026, time.November, 1, 12, 0, 0, 0, time.UTC), Seconds: 30, Kind: segment.AwardFirst, Rank: 1,
	}}, before)

	refreshWithoutSourceReads(t, fixture, definition)

	require.Equal(t, before, readAwardFacts(t, fixture.client, definition))
}

func refreshWithoutSourceReads(t *testing.T, fixture segmentHistory, definition uuid.UUID) {
	t.Helper()

	locked, err := fixture.client.Tx(context.WithoutCancel(t.Context()))
	require.NoError(t, err)
	defer func() { require.NoError(t, locked.Rollback()) }()

	_, err = locked.ExecContext(t.Context(), "LOCK TABLE activities,recordings,activity_samples IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)
	// A join back to these tables blocks and fails this bounded publication.
	refreshCtx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()

	views := segmentviews.New(fixture.client)
	require.NoError(t, views.CreateStandings(refreshCtx, fixture.owner, definition))
	require.NoError(t, views.CreateAchievements(refreshCtx, fixture.owner, definition))
}

type savedAward struct {
	ActivityID, RecordingID, SegmentID, Owner uuid.UUID
	StartedAt                                 time.Time
	Nanoseconds                               int
	Seconds                                   float64
	Kind                                      string
	Rank                                      int
}

func readAwardFacts(t *testing.T, client *ent.Client, definition uuid.UUID) []savedAward {
	t.Helper()

	rows, err := client.QueryContext(t.Context(), `SELECT activity_id,recording_id,segment_id,user_pid,
 started_at,started_at_ns,duration_seconds,kind,personal_rank FROM segment_awards
 WHERE segment_id=$1 ORDER BY started_at,started_at_ns,effort_id`, definition)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()

	result := []savedAward{}
	for rows.Next() {
		var award savedAward
		require.NoError(t, rows.Scan(&award.ActivityID, &award.RecordingID, &award.SegmentID, &award.Owner,
			&award.StartedAt, &award.Nanoseconds, &award.Seconds, &award.Kind, &award.Rank))
		award.StartedAt = award.StartedAt.UTC()
		result = append(result, award)
	}
	require.NoError(t, rows.Err())

	return result
}
