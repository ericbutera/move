package ingestion_test

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/ericbutera/move/workers/ingestion/workflows"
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

func TestSegmentDeletionUsesTheExactReferenceAndPreservesRetryableFailures(t *testing.T) {
	t.Parallel()

	for _, result := range []error{nil, io.ErrUnexpectedEOF} {
		storage, steps := segmentMutationSteps(t)
		reference := segment.Reference{ID: uuid.New(), UserID: uuid.New(), CreatedAt: time.Now()}
		storage.On("Delete", mock.Anything, reference).Return(result).Once()
		require.ErrorIs(t, steps.ApplySegmentDeletion(t.Context(), reference), result)
	}
}

func TestInvalidSegmentDeletionStopsRetries(t *testing.T) {
	t.Parallel()

	for _, failure := range []struct {
		err  error
		kind string
	}{
		{segment.ErrNotFound, workflows.SegmentNotFoundError},
		{segment.ErrInvalidReference, "InvalidSegment"},
	} {
		storage, steps := segmentMutationSteps(t)
		storage.On("Delete", mock.Anything, mock.Anything).Return(failure.err).Once()
		err := steps.ApplySegmentDeletion(t.Context(), segment.Reference{})

		var typed *temporal.ApplicationError
		require.ErrorAs(t, err, &typed)
		require.True(t, typed.NonRetryable())
		require.Equal(t, failure.kind, typed.Type())
	}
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
