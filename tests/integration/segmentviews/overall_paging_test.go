//go:build integration

package segmentviews_test

import (
	"fmt"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent/segmentglobaleffort"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestGlobalLeaderboardPagesPastRepeatedRiderFactsAndKeepsExactTieOrder(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	first := fixture.record(t, 1, 40, "a")
	definition := fixture.segment(t, "d", first)
	// Saved-fact fixture: 1,001 equal efforts from one rider cross the candidate page boundary.
	_, err := fixture.client.ExecContext(t.Context(), `INSERT INTO segment_global_efforts
 (effort_id,segment_id,recording_id,activity_id,user_pid,started_at,started_at_ns,duration_seconds)
 SELECT md5('repeated-effort-'||n)::uuid,e.segment_id,e.recording_id,e.activity_id,e.user_pid,e.started_at,e.started_at_ns,e.duration_seconds
 FROM segment_global_efforts e CROSS JOIN generate_series(1,1000) n WHERE e.segment_id=$1`, definition)
	require.NoError(t, err)
	other := teststorage.User(t, fixture.client)
	rival := publish(t, fixture.client, other, 2, 50, "b")
	require.NoError(t, segments.New(fixture.client).MatchDefinition(t.Context(), rival, definition))
	views := segmentviews.New(fixture.client)
	require.NoError(t, views.CreateOverallStandings(t.Context(), definition))
	page, err := views.Efforts(t.Context(), fixture.owner, models.SegmentEffortsRequest{ID: definition, Page: 1, Sort: models.SegmentSortOverall})
	require.NoError(t, err)
	require.Len(t, page.Efforts, 2)
	require.Equal(t, new(1), page.Efforts[0].OverallRank)
	require.Equal(t, new(2), page.Efforts[1].OverallRank)
	minimum, err := fixture.client.SegmentGlobalEffort.Query().Where(segmentglobaleffort.SegmentIDEQ(definition), segmentglobaleffort.UserPidEQ(fixture.owner)).Order(segmentglobaleffort.ByID()).First(t.Context())
	require.NoError(t, err)
	require.Equal(t, minimum.ID, page.Efforts[0].ID)
}

func TestGlobalTieCutoffRetainsExactlyTenRidersInExactTimeOrder(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	first := fixture.record(t, 1, 40, "a")
	definition := fixture.segment(t, "d", first)
	for index := range 11 {
		owner := teststorage.User(t, fixture.client)
		reference := publish(t, fixture.client, owner, index+2, 40, fmt.Sprintf("%x", index))
		require.NoError(t, segments.New(fixture.client).MatchDefinition(t.Context(), reference, definition))
	}
	views := segmentviews.New(fixture.client)
	require.NoError(t, views.CreateOverallStandings(t.Context(), definition))
	page, err := views.Efforts(t.Context(), fixture.owner, models.SegmentEffortsRequest{ID: definition, Page: 1, Sort: models.SegmentSortOverall})
	require.NoError(t, err)
	require.Len(t, page.Efforts, 10)
	for index, effort := range page.Efforts {
		require.Equal(t, new(1), effort.OverallRank)
		require.Equal(t, index+1, effort.StartedAt.Day())
	}
}
