package ingestion_test

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var errRegenerationMockResult = errors.New("invalid regeneration mock result")

type regenerationStorage struct {
	ingestion.SegmentOutputs
	mock.Mock
}

func (storage *regenerationStorage) MatchRegenerationPage(ctx context.Context, page segment.RegenerationPage) ([]activity.Reference, error) {
	result := storage.Called(ctx, page)

	references, ok := result.Get(0).([]activity.Reference)
	if !ok {
		return nil, errRegenerationMockResult
	}

	return references, result.Error(1)
}

func (storage *regenerationStorage) RegenerationRiders(ctx context.Context, ids []uuid.UUID, after uuid.UUID) ([]uuid.UUID, error) {
	result := storage.Called(ctx, ids, after)

	riders, ok := result.Get(0).([]uuid.UUID)
	if !ok {
		return nil, errRegenerationMockResult
	}

	return riders, result.Error(1)
}

type regenerationViews struct {
	ingestion.SegmentViews
	mock.Mock
}

func (storage *regenerationViews) CreateEffortViews(ctx context.Context, reference activity.Reference, id uuid.UUID) error {
	return storage.Called(ctx, reference, id).Error(0)
}

func TestRegenerationMatchingGroupsReadinessByOwnerAndContinuesAfterFailure(t *testing.T) {
	t.Parallel()

	left, right := uuid.New(), uuid.New()
	references := []activity.Reference{{ID: uuid.New(), UserID: left}, {ID: uuid.New(), UserID: right}, {ID: uuid.New(), UserID: left}}
	storage := &matchingSummaryStorage{}
	storage.On("CreateMatchingSummaries", mock.Anything, []activity.Reference{references[0], references[2]}).Return(io.ErrUnexpectedEOF).Once()
	storage.On("CreateMatchingSummaries", mock.Anything, []activity.Reference{references[1]}).Return(nil).Once()
	steps := ingestion.Activities{Readiness: storage}
	require.ErrorIs(t, steps.PublishRegenerationMatching(t.Context(), references), io.ErrUnexpectedEOF)
	storage.AssertExpectations(t)
}

func TestRegenerationViewsAttemptsEveryReferenceAndReturnsFailures(t *testing.T) {
	t.Parallel()

	references := []activity.Reference{{ID: uuid.New()}, {ID: uuid.New()}}
	id := uuid.New()
	storage := &regenerationViews{}
	storage.On("CreateEffortViews", mock.Anything, references[0], id).Return(io.ErrUnexpectedEOF).Once()
	storage.On("CreateEffortViews", mock.Anything, references[1], id).Return(nil).Once()
	steps := ingestion.Activities{SegmentViews: storage}
	require.ErrorIs(t, steps.CreateRegenerationViews(t.Context(), references, id), io.ErrUnexpectedEOF)
	storage.AssertExpectations(t)
}

func TestRegenerationWorkerPassesFrozenIdentitiesAndRiderCursor(t *testing.T) {
	t.Parallel()

	storage := &regenerationStorage{}
	page := segment.RegenerationPage{Definition: segment.Reference{ID: uuid.New()}, Activities: []activity.Reference{{ID: uuid.New()}}}
	storage.On("MatchRegenerationPage", mock.Anything, page).Return(page.Activities, nil).Once()

	after, owner := uuid.New(), uuid.New()
	ids := []uuid.UUID{page.Definition.ID}
	storage.On("RegenerationRiders", mock.Anything, ids, after).Return([]uuid.UUID{owner}, nil).Once()
	steps := ingestion.Activities{Segments: storage}
	references, err := steps.RematchSegmentPage(t.Context(), page)
	require.NoError(t, err)
	require.Equal(t, page.Activities, references)
	riders, err := steps.ListRegenerationRiders(t.Context(), ids, after)
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{owner}, riders)
	storage.AssertExpectations(t)
}
