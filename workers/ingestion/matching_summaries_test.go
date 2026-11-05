package ingestion_test

import (
	"context"
	"io"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type matchingSummaryStorage struct{ mock.Mock }

func (storage *matchingSummaryStorage) CreateMatchingSummaries(ctx context.Context,
	references []activity.Reference,
) error {
	return storage.Called(ctx, references).Error(0)
}

func TestMatchingSummaryActivityPreservesTheSourcePageAndFailures(t *testing.T) {
	t.Parallel()

	for _, result := range []error{nil, io.ErrUnexpectedEOF} {
		storage := &matchingSummaryStorage{}
		references := []activity.Reference{{ID: uuid.New(), UserID: uuid.New(), RecordingID: uuid.New()}}
		storage.On("CreateMatchingSummaries", mock.Anything, references).Return(result).Once()
		steps := ingestion.Activities{Readiness: storage}
		require.ErrorIs(t, steps.CreateMatchingSummaries(t.Context(), references), result)
		storage.AssertExpectations(t)
	}
}
