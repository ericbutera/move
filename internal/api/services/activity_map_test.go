package services_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type mapRepository struct {
	services.ActivityRepository

	owner, id uuid.UUID
	result    models.ActivityMap
	err       error
}

func (repository *mapRepository) Map(_ context.Context, owner, id uuid.UUID) (models.ActivityMap, error) {
	repository.owner, repository.id = owner, id

	return repository.result, repository.err
}

func TestActivityMapPassesAuthenticatedSelectionToSnapshotRead(t *testing.T) {
	t.Parallel()

	owner, id := uuid.New(), uuid.New()
	repository := &mapRepository{result: models.ActivityMap{RecordingID: uuid.New()}}
	result, err := services.NewActivities(repository).Map(t.Context(), owner, id)
	require.NoError(t, err)
	require.Equal(t, repository.result, result)
	require.Equal(t, owner, repository.owner)
	require.Equal(t, id, repository.id)
	repository.err = activity.ErrNotFound
	_, err = services.NewActivities(repository).Map(t.Context(), owner, id)
	require.ErrorIs(t, err, activity.ErrNotFound)
}
