//go:build integration

package segmentviews_test

import (
	"fmt"
	"testing"

	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/stretchr/testify/require"
)

func TestActivityGroupPaginationUsesThePublishedDefinitionCount(t *testing.T) {
	t.Parallel()
	_, fixture := newCountFixture(t)
	for index := range 25 {
		createDefinitionWithHash(t, fixture.client, fixture.reference.UserID, fmt.Sprintf("%064x", index))
	}
	require.NoError(t, segments.New(fixture.client).MatchActivity(t.Context(), fixture.reference))
	publishMatchingSummary(t, fixture.client, fixture.reference)
	lockRunSources(t, fixture)
	first, last := fixture.groups(t, 1), fixture.groups(t, 2)
	require.Equal(t, 26, first.Total)
	require.Equal(t, 26, last.Total)
	require.Len(t, first.Groups, 25)
	require.Len(t, last.Groups, 1)
	for _, group := range first.Groups {
		require.NotEqual(t, last.Groups[0].SegmentID, group.SegmentID)
	}
}
