package ingestion_test

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/temporal"
)

type segmentMutationStorage struct {
	ingestion.SegmentOutputs
	mock.Mock
}

func (storage *segmentMutationStorage) Delete(ctx context.Context, reference segment.Reference) error {
	return storage.Called(ctx, reference).Error(0)
}

func segmentMutationSteps(t *testing.T) (*segmentMutationStorage, *ingestion.Activities) {
	t.Helper()

	storage := &segmentMutationStorage{}

	t.Cleanup(func() { storage.AssertExpectations(t) })

	return storage, &ingestion.Activities{Segments: storage}
}

func (storage *segmentMutationStorage) SetProcessing(ctx context.Context, reference segment.Reference,
	status segment.ProcessingStatus,
) (bool, error) {
	result := storage.Called(ctx, reference, status)

	return result.Bool(0), result.Error(1)
}

func TestSegmentProcessingPassesThroughOwnershipAndRetryableFailure(t *testing.T) {
	t.Parallel()

	for _, failure := range []error{nil, io.ErrUnexpectedEOF} {
		storage, steps := segmentMutationSteps(t)
		reference := segment.Reference{ID: uuid.New(), UserID: uuid.New(), CreatedAt: time.Now()}
		storage.On("SetProcessing", mock.Anything, reference, segment.ProcessingReady).Return(failure == nil, failure).Once()
		changed, err := steps.SetSegmentProcessing(t.Context(), reference, segment.ProcessingReady)
		require.ErrorIs(t, err, failure)
		require.Equal(t, failure == nil, changed)
	}
}

func TestQueuedDeletionRejectsBeforeAccessingStorage(t *testing.T) {
	t.Parallel()

	steps := ingestion.Activities{}
	err := steps.ApplySegmentDeletion(t.Context(), segment.Reference{})

	var failure *temporal.ApplicationError
	require.ErrorAs(t, err, &failure)
	require.True(t, failure.NonRetryable())
	require.Equal(t, "ImmutableSegment", failure.Type())
}
