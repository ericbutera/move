//go:build integration

package activities_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	"github.com/stretchr/testify/require"
)

// Extend the existing native FIT pipeline fixture through typed comparison publication.
func assertNativeComparison(t *testing.T, client *ent.Client,
	reference activity.Reference, effort models.ActivitySegmentEffort,
) {
	t.Helper()

	views := segmentviews.New(client)
	require.NoError(t, views.CreateEffortViews(t.Context(), reference, effort.SegmentID))
	comparison, err := views.Comparison(t.Context(), reference.UserID, models.SegmentComparisonRequest{
		ID: effort.SegmentID, Efforts: effort.ID.String(),
	})
	require.NoError(t, err)
	require.Len(t, comparison.Efforts, 1)
	points := comparison.Efforts[0].Points
	require.GreaterOrEqual(t, len(points), 2)
	require.LessOrEqual(t, len(points), 2000)
	require.NotNil(t, effort.DurationSeconds)
	require.InDelta(t, 0, points[0].ElapsedSeconds, 1e-6)
	require.InDelta(t, *effort.DurationSeconds, points[len(points)-1].ElapsedSeconds, 1e-6)
	require.InDelta(t, 1, points[len(points)-1].Progress, 1e-9)
	for index := 1; index < len(points); index++ {
		require.GreaterOrEqual(t, points[index].ElapsedSeconds, points[index-1].ElapsedSeconds)
	}
}
