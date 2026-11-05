//go:build integration

package segmentviews_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func publishMatchingSummary(t *testing.T, client *ent.Client, references ...activity.Reference) {
	t.Helper()
	require.NoError(t, activities.NewRepository(client).CreateMatchingSummaries(t.Context(), references))
}

func (fixture analysisFixture) publishReadiness(t *testing.T) {
	t.Helper()
	publishMatchingSummary(t, fixture.client, fixture.reference)
}

func requireSavedMatchingCount(t *testing.T, client *ent.Client, reference activity.Reference, expected int) {
	t.Helper()
	rows, err := client.QueryContext(t.Context(), "SELECT count(*) FROM recording_match_summaries WHERE recording_id=$1",
		reference.RecordingID)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	require.True(t, rows.Next())
	var count int
	require.NoError(t, rows.Scan(&count))
	require.Equal(t, expected, count)
	require.NoError(t, rows.Err())
}

func requireCompletedEmptySummaries(t *testing.T, client *ent.Client, owner uuid.UUID, expected int) {
	t.Helper()
	rows, err := client.QueryContext(t.Context(), `SELECT count(*) FROM recording_match_summaries
 WHERE user_pid=$1 AND effort_count=0 AND matching_complete AND playback_complete AND NOT playback_populated`, owner)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	require.True(t, rows.Next())
	var count int
	require.NoError(t, rows.Scan(&count))
	require.Equal(t, expected, count)
	require.NoError(t, rows.Err())
}
