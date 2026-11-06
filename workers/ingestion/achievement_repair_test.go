package ingestion_test

import (
	"context"
	"io"
	"testing"

	"github.com/ericbutera/move/workers/ingestion"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type repairViews struct {
	ingestion.SegmentViews
	mock.Mock
}

func (storage *repairViews) RebuildEarnedAwards(ctx context.Context, owner, id uuid.UUID) error {
	return storage.Called(ctx, owner, id).Error(0)
}

type repairHighlights struct {
	ingestion.AchievementOutputs
	mock.Mock
}

func (storage *repairHighlights) ClearAchievementSummaries(ctx context.Context, owner uuid.UUID) error {
	return storage.Called(ctx, owner).Error(0)
}

func TestAchievementRepairActivitiesPreserveOwnershipAndFailures(t *testing.T) {
	t.Parallel()

	for _, result := range []error{nil, io.ErrUnexpectedEOF} {
		owner, definition := uuid.New(), uuid.New()
		views, highlights := &repairViews{}, &repairHighlights{}
		views.On("RebuildEarnedAwards", mock.Anything, owner, definition).Return(result).Once()
		highlights.On("ClearAchievementSummaries", mock.Anything, owner).Return(result).Once()
		steps := ingestion.Activities{SegmentViews: views, Achievements: highlights}
		require.ErrorIs(t, steps.RebuildEarnedAchievements(t.Context(), owner, definition), result)
		require.ErrorIs(t, steps.ClearUserAchievementHighlights(t.Context(), owner), result)
		views.AssertExpectations(t)
		highlights.AssertExpectations(t)
	}
}
