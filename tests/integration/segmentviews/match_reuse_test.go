//go:build integration

package segmentviews_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	"github.com/stretchr/testify/require"
)

func TestAutomaticBackfillPreservesCompletedMatchesAndPlayback(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	reference := fixture.record(t, 1, 30, "a")
	definition := fixture.segment(t, "d", reference)
	before := fixture.comparison(t, definition)
	measured, reads := countSourceReads(fixture.connection)
	require.NoError(t, segments.New(measured).EnsureDefinition(t.Context(), reference, definition))
	require.NoError(t, segmentviews.New(measured).CreateEffortViews(t.Context(), reference, definition))
	require.Equal(t, sourceReads{}, *reads)
	require.Equal(t, before, fixture.comparison(t, definition))
}

func TestAutomaticBackfillReusesCompletedNoMatchResults(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	reference := fixture.record(t, 1, 30, "a")
	require.NoError(t, fixture.client.Activity.UpdateOneID(reference.ID).SetSport(activity.SportHike).Exec(t.Context()))
	definition := createDefinitionWithHash(t, fixture.client, fixture.owner, "d")
	matches := segments.New(fixture.client)
	require.NoError(t, matches.EnsureDefinition(t.Context(), reference, definition.ID))
	measured, reads := countSourceReads(fixture.connection)
	require.NoError(t, segments.New(measured).EnsureDefinition(t.Context(), reference, definition.ID))
	require.NoError(t, segmentviews.New(measured).CreateEffortViews(t.Context(), reference, definition.ID))
	require.Equal(t, sourceReads{}, *reads)
	requireActivityViewCounts(t, fixture.client, reference, [3]int{})
}
