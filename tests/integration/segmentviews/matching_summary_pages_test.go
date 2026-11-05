//go:build integration

package segmentviews_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestMatchingSummaryPagesPublishCompletedZeroWithoutSourceReads(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	for index := range 26 {
		value := fixtureRecording(fixture.owner, 1, 30, "a")
		value.Source.SHA256 = fmt.Sprintf("%064x", index+1)
		value.Source.RawActivity = fmt.Sprintf("file:///activity-%d.fit", index)
		publishValue(t, fixture.client, value)
	}
	locked, err := fixture.client.Tx(context.WithoutCancel(t.Context()))
	require.NoError(t, err)
	defer func() { require.NoError(t, locked.Rollback()) }()
	_, err = locked.ExecContext(t.Context(), "LOCK TABLE activity_samples IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	repository := activities.NewRepository(fixture.client)
	after, published := uuid.Nil, 0
	for {
		page, err := repository.SelectedPage(ctx, fixture.owner, after)
		require.NoError(t, err)
		require.NoError(t, repository.CreateMatchingSummaries(ctx, page))
		published += len(page)
		for _, reference := range page {
			requireSavedMatchingCount(t, fixture.client, reference, 1)
		}
		if len(page) < 25 {
			break
		}
		after = page[len(page)-1].ID
	}
	require.Equal(t, 26, published)
	requireCompletedEmptySummaries(t, fixture.client, fixture.owner, published)
	require.NoError(t, repository.CreateMatchingSummaries(ctx, nil))
	require.ErrorIs(t, repository.CreateMatchingSummaries(ctx, make([]activity.Reference, 26)), activity.ErrInvalidReference)
}
