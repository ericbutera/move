//go:build integration

package segmentviews_test

import (
	"testing"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestExactTimeTiesKeepStableRanksAndEarnedHistory(t *testing.T) {
	t.Parallel()

	fixture := newSegmentHistory(t)
	first, second := fixture.record(t, 1, 20, "a"), fixture.record(t, 1, 20, "b")
	definition := fixture.segment(t, "d", first, second)
	before := fixture.efforts(t, definition)
	require.Len(t, before, 2)
	require.Less(t, before[0].ID.String(), before[1].ID.String())
	require.Equal(t, []int{1, 1}, []int{*before[0].Rank, *before[1].Rank})
	require.Equal(t, map[uuid.UUID]string{first.ID: segment.AwardFirst, second.ID: segment.AwardMatchedBest}, readAwardKinds(t, fixture.client, fixture.owner, definition))

	fixture.refresh(t, definition)
	require.Equal(t, before, fixture.efforts(t, definition))
	require.NoError(t, activities.NewRepository(fixture.client).Delete(t.Context(), fixture.owner, before[0].ActivityID))
	fixture.refresh(t, definition)

	survivor := before[1]
	require.Equal(t, []segment.Attempt{survivor}, fixture.efforts(t, definition))
}
