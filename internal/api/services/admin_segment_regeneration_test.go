package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type regenerationRepository struct {
	services.AdminSegmentRepository

	references []segment.Reference
	owner      uuid.UUID
	ids        []uuid.UUID
	err        error
}

func (repository *regenerationRepository) RegenerationReferences(_ context.Context, owner uuid.UUID, ids []uuid.UUID) ([]segment.Reference, error) {
	repository.owner, repository.ids = owner, ids

	return repository.references, repository.err
}

type regenerationQueue struct {
	state segment.Regeneration
	calls int
	err   error
}

func (queue *regenerationQueue) RegenerateSegments(_ context.Context, state segment.Regeneration) (string, string, error) {
	queue.state = state
	queue.calls++

	return "batch", "run", queue.err
}

func regenerationReference(owner uuid.UUID) segment.Reference {
	return segment.Reference{ID: uuid.New(), UserID: owner, CreatedAt: time.Date(2026, time.November, 9, 12, 0, 0, 0, time.UTC), SHA256: "saved-source", Rematch: true}
}

func TestAdminSegmentRegenerationQueuesFrozenOwnedSelectionAndActor(t *testing.T) {
	t.Parallel()

	owner, actor := uuid.New(), uuid.New()
	references := []segment.Reference{regenerationReference(owner), regenerationReference(owner)}
	repository := &regenerationRepository{references: references}
	queue := &regenerationQueue{}
	service := services.NewAdminSegments(transferUsers{}, repository, nil, queue)
	request := models.AdminSegmentRegenerateRequest{ID: owner}
	request.Body.IDs = []uuid.UUID{references[0].ID, references[1].ID}
	result, err := service.Regenerate(t.Context(), actor, request)
	require.NoError(t, err)
	require.Equal(t, owner, repository.owner)
	require.Equal(t, request.Body.IDs, repository.ids)
	require.Equal(t, actor, queue.state.RequestedBy)
	require.Equal(t, owner, queue.state.UserID)
	require.Equal(t, references, queue.state.Segments)
	require.Equal(t, 2, result.SegmentCount)
	require.Equal(t, models.WorkflowReference{WorkflowID: "batch", RunID: "run"}, result.Task)
	require.Equal(t, 1, queue.calls)
}

func TestAdminSegmentRegenerationRejectsInvalidOrMissingSelectionBeforeQueueing(t *testing.T) {
	t.Parallel()

	owner, actor, id := uuid.New(), uuid.New(), uuid.New()
	for _, ids := range [][]uuid.UUID{nil, {uuid.Nil}, {id, id}, make([]uuid.UUID, segment.MaxRegenerationSegments+1)} {
		service := services.NewAdminSegments(nil, nil, nil, nil)
		request := models.AdminSegmentRegenerateRequest{ID: owner}
		request.Body.IDs = ids
		_, err := service.Regenerate(t.Context(), actor, request)
		require.ErrorIs(t, err, models.ErrAdminSegmentSelection)
	}

	queue := &regenerationQueue{}
	service := services.NewAdminSegments(transferUsers{}, &regenerationRepository{}, nil, queue)
	request := models.AdminSegmentRegenerateRequest{ID: owner}
	request.Body.IDs = []uuid.UUID{id}
	_, err := service.Regenerate(t.Context(), actor, request)
	require.ErrorIs(t, err, segment.ErrNotFound)
	require.Zero(t, queue.calls)
}

func TestAdminSegmentRegenerationPreservesMissingUserAndQueueFailures(t *testing.T) {
	t.Parallel()

	owner, actor := uuid.New(), uuid.New()
	reference := regenerationReference(owner)
	request := models.AdminSegmentRegenerateRequest{ID: owner}
	request.Body.IDs = []uuid.UUID{reference.ID}
	service := services.NewAdminSegments(transferUsers{err: models.ErrAdminNotFound}, nil, nil, nil)
	_, err := service.Regenerate(t.Context(), actor, request)
	require.ErrorIs(t, err, models.ErrAdminNotFound)

	queue := &regenerationQueue{err: segment.ErrMutationInProgress}
	service = services.NewAdminSegments(transferUsers{}, &regenerationRepository{references: []segment.Reference{reference}}, nil, queue)
	_, err = service.Regenerate(t.Context(), actor, request)
	require.ErrorIs(t, err, segment.ErrMutationInProgress)
}
