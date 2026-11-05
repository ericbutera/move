//go:build integration

package segmentviews_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestActivityGroupsUseAllRunsAndKeepPagesBoundToOneRecording(t *testing.T) {
	t.Parallel()
	fixture := newRunFixture(t)
	before := fixture.groups(t, 1)
	fixture.matchRuns(t)
	require.Equal(t, before, fixture.groups(t, 1), "retry replaces the same group")
	lockRunSources(t, fixture)
	first, last := fixture.runs(t, 1), fixture.runs(t, 2)
	requireRunPages(t, first, last)
	require.Len(t, before.Groups, 1)
	group := before.Groups[0]
	require.Equal(t, 26, group.EffortCount)
	require.Equal(t, new(last.Efforts[0].ID), group.BestEffortID)
	require.Equal(t, new(10.0), group.BestDurationSeconds)
	require.Equal(t, new(155.0), group.PeakHeartRateBPM)
	require.Equal(t, new(segment.TrendFaster), group.Trend)
	require.Equal(t, new(1), group.PersonalRank)
	require.Equal(t, new(segment.AwardPersonalBest), last.Efforts[0].Award)
}

func requireRunPages(t *testing.T, first, last models.ActivitySegmentRuns) {
	t.Helper()
	require.Equal(t, first.RecordingID, last.RecordingID)
	require.Equal(t, first.RecordingSHA256, last.RecordingSHA256)
	require.Equal(t, 26, first.Total)
	require.Equal(t, 26, last.Total)
	require.Len(t, first.Efforts, 25)
	require.Len(t, last.Efforts, 1)
	require.Equal(t, new(155.0), last.Efforts[0].MaxHeartRateBPM)
	require.Equal(t, "ready", last.Efforts[0].PlaybackStatus)
}

func TestActivityGroupReadsRejectForeignOwnersSegmentsAndReplacedRecordings(t *testing.T) {
	t.Parallel()
	fixture := newRunFixture(t)
	repository := activities.NewRepository(fixture.client)
	request := models.ActivitySegmentsRequest{ID: fixture.reference.ID, Page: 1}
	_, err := repository.SegmentGroups(t.Context(), uuid.New(), request, fixture.reference.RecordingID)
	require.ErrorIs(t, err, activity.ErrNotFound)
	_, err = repository.SegmentRuns(t.Context(), fixture.reference.UserID,
		models.ActivitySegmentRunsRequest{ActivitySegmentsRequest: request, SegmentID: uuid.New()}, fixture.reference.RecordingID)
	require.ErrorIs(t, err, activity.ErrNotFound)
	mutateSource(t, fixture.client, fixture.reference, "replace")
	_, err = repository.SegmentGroups(t.Context(), fixture.reference.UserID, request, fixture.reference.RecordingID)
	require.ErrorIs(t, err, activity.ErrNotFound)
}
