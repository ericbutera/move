//go:build integration

package segments_test

import (
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestSegmentProcessingPreservesCompletedStatisticsAndOwner(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner, other := teststorage.User(t, client), teststorage.User(t, client)
	repository := segments.New(client)
	saved, err := repository.Create(t.Context(), owner, segmentDefinition(t))
	require.NoError(t, err)
	require.Equal(t, segment.ProcessingPending, saved.ProcessingStatus)
	require.NoError(t, segmentviews.New(client).CreateStandings(t.Context(), owner, saved.ID))
	for _, status := range []segment.ProcessingStatus{
		segment.ProcessingReady, segment.ProcessingPending, segment.ProcessingFailed, segment.ProcessingCancelled,
	} {
		changed, writeErr := repository.SetProcessing(t.Context(), saved.Reference(owner), status)
		require.NoError(t, writeErr)
		require.True(t, changed)
		rows, readErr := repository.FindPage(t.Context(), owner, models.SegmentListRequest{Limit: 25})
		require.NoError(t, readErr)
		require.Len(t, rows, 1)
		require.Equal(t, status, rows[0].ProcessingStatus)
		require.NotNil(t, rows[0].Statistics)
		require.Zero(t, rows[0].Statistics.EffortCount)
	}
	changed, err := repository.SetProcessing(t.Context(), saved.Reference(other), segment.ProcessingReady)
	require.NoError(t, err)
	require.False(t, changed)
}
