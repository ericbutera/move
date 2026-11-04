package ingestion_test

import (
	"context"
	"io"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/temporal"
)

type mutationStorage struct{ mock.Mock }

func (storage *mutationStorage) Update(ctx context.Context, owner uuid.UUID,
	request models.UpdateActivityRequest,
) (models.ActivityDetails, error) {
	return models.ActivityDetails{}, storage.Called(ctx, owner, request).Error(0)
}

func (storage *mutationStorage) Delete(ctx context.Context, owner, id uuid.UUID) error {
	return storage.Called(ctx, owner, id).Error(0)
}

func (storage *mutationStorage) ReplacementSource(ctx context.Context, owner, id uuid.UUID,
) (activity.Replacement, error) {
	return activity.Replacement{
		Source:   activity.Import{UserID: owner},
		Expected: activity.Reference{ID: id, UserID: owner},
	}, storage.Called(ctx, owner, id).Error(0)
}

func TestMutationActivitiesUseOwnedStorageAndCompactSourceReferences(t *testing.T) {
	t.Parallel()

	storage, steps := mutationSteps(t)
	owner, id := uuid.New(), uuid.New()
	request := models.UpdateActivityRequest{ID: id}
	storage.On("Update", mock.Anything, owner, request).Return(nil).Once()
	storage.On("ReplacementSource", mock.Anything, owner, id).Return(nil).Once()
	storage.On("Delete", mock.Anything, owner, id).Return(nil).Once()
	replacement, err := steps.ApplyActivityEdit(t.Context(), owner, request)
	require.NoError(t, err)
	require.Equal(t, owner, replacement.Source.UserID)
	require.Equal(t, id, replacement.Expected.ID)
	require.NoError(t, steps.ApplyActivityDeletion(t.Context(), owner, id))
}

func TestMissingActivityStopsMutationRetries(t *testing.T) {
	t.Parallel()

	storage, steps := mutationSteps(t)
	storage.On("Update", mock.Anything, mock.Anything, mock.Anything).Return(activity.ErrNotFound).Once()
	storage.On("Delete", mock.Anything, mock.Anything, mock.Anything).Return(activity.ErrNotFound).Once()

	_, err := steps.ApplyActivityEdit(t.Context(), uuid.New(), models.UpdateActivityRequest{ID: uuid.New()})
	requireMissingMutation(t, err)
	requireMissingMutation(t, steps.ApplyActivityDeletion(t.Context(), uuid.New(), uuid.New()))
}

func TestSourceReadFailureAfterEditRemainsRetryable(t *testing.T) {
	t.Parallel()

	storage, steps := mutationSteps(t)
	failure := io.ErrUnexpectedEOF

	storage.On("Update", mock.Anything, mock.Anything, mock.Anything).Return(nil).Once()
	storage.On("ReplacementSource", mock.Anything, mock.Anything, mock.Anything).Return(failure).Once()

	_, err := steps.ApplyActivityEdit(t.Context(), uuid.New(), models.UpdateActivityRequest{ID: uuid.New()})
	require.ErrorIs(t, err, failure)
}

func mutationSteps(t *testing.T) (*mutationStorage, *ingestion.Activities) {
	t.Helper()

	storage := &mutationStorage{}

	t.Cleanup(func() { storage.AssertExpectations(t) })

	return storage, &ingestion.Activities{Mutations: storage}
}

func requireMissingMutation(t *testing.T, err error) {
	t.Helper()

	var failure *temporal.ApplicationError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, workflows.ActivityNotFoundError, failure.Type())
	require.True(t, failure.NonRetryable())
}
