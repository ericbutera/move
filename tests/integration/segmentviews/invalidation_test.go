//go:build integration

package segmentviews_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/stretchr/testify/require"
)

func TestSourceChangesInvalidateOnlyTheirRecordingOutputs(t *testing.T) {
	t.Parallel()

	for _, operation := range []string{"delete", "sport", "replace"} {
		t.Run(operation, func(t *testing.T) {
			t.Parallel()
			fixture := newSegmentHistory(t)
			changed := fixture.record(t, 1, 20, "a")
			survivor := fixture.record(t, 2, 30, "b")
			affected := fixture.segment(t, "d", changed, survivor)
			untouched := fixture.record(t, 3, 40, "c")
			unrelated := fixture.segment(t, "e", untouched)
			before := fixture.efforts(t, unrelated)
			requireSingleEffort(t, before, untouched, 1, new(segment.AwardFirst))

			mutateSource(t, fixture.client, changed, operation)

			require.Equal(t, before, fixture.efforts(t, unrelated))
			requireSingleEffort(t, fixture.efforts(t, affected), survivor, 2, new(segment.AwardSecondBest))
			fixture.refresh(t, affected)
			requireSingleEffort(t, fixture.efforts(t, affected), survivor, 1, new(segment.AwardSecondBest))
			fixture.refresh(t, affected) // Repeating finalization must succeed too.
		})
	}
}

func TestDeletingAnUnmatchedRecordingLeavesSegmentHistoryAlone(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	definition := fixture.segment(t, "d", fixture.record(t, 1, 20, "a"))
	unmatched := fixture.record(t, 2, 30, "b")
	before := fixture.efforts(t, definition)

	mutateSource(t, fixture.client, unmatched, "delete")

	require.Equal(t, before, fixture.efforts(t, definition))
}

func TestDeletingActivityDoesNotWaitForOtherSegmentRows(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	changed := fixture.record(t, 2, 20, "a")
	survivor := fixture.record(t, 1, 30, "b")
	definition := fixture.segment(t, "d", changed, survivor)
	before := fixture.efforts(t, definition)
	requireSingleEffort(t, before[1:], survivor, 2, new(segment.AwardSecondBest))
	holdSegmentResultLocks(t, fixture.client, definition, before[1].ID)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	require.NoError(t, activities.NewRepository(fixture.client).Delete(ctx, fixture.owner, changed.ID))

	requireClearedRecording(t, fixture.client, changed.RecordingID)
	require.Equal(t, before[1:], fixture.efforts(t, definition))
}
