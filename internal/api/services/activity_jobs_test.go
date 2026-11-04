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

type jobSources struct {
	services.ActivityJobRepository

	owner, id uuid.UUID
}

func (source jobSources) ReplacementSource(_ context.Context, owner, id uuid.UUID) (activity.Replacement, error) {
	if source.owner != owner || source.id != id {
		return activity.Replacement{}, activity.ErrNotFound
	}

	return activity.Replacement{
		Source:   activity.Import{UserID: owner},
		Expected: activity.Reference{ID: id, UserID: owner},
	}, nil
}

type jobScheduler struct {
	services.ActivityWorkflowStarter

	calls         int
	mutationError error
	replacement   activity.Replacement
}

func (scheduler *jobScheduler) Reprocess(_ context.Context, replacement activity.Replacement) error {
	scheduler.calls++
	scheduler.replacement = replacement

	return nil
}

func (scheduler *jobScheduler) Rebuild(ctx context.Context, replacement activity.Replacement) error {
	return scheduler.Reprocess(ctx, replacement)
}

func TestExplicitRebuildingAuthorizesTheSourceBeforeScheduling(t *testing.T) {
	t.Parallel()

	owner, id := uuid.New(), uuid.New()
	scheduler := &jobScheduler{}
	service := services.NewActivityJobs(jobSources{owner: owner, id: id}, scheduler)
	require.NoError(t, service.Reprocess(t.Context(), owner, id))
	require.NoError(t, service.Rebuild(t.Context(), owner, id))
	require.Equal(t, 2, scheduler.calls)
	require.Equal(t, owner, scheduler.replacement.Source.UserID)
	require.Equal(t, id, scheduler.replacement.Expected.ID)
	require.ErrorIs(t, service.Reprocess(t.Context(), uuid.New(), id), activity.ErrNotFound)
	require.Equal(t, 2, scheduler.calls, "another owner must not enqueue processing")
}

func (source jobSources) Update(ctx context.Context, owner uuid.UUID, request models.UpdateActivityRequest,
) (models.ActivityDetails, error) {
	_, err := source.ReplacementSource(ctx, owner, request.ID)

	var result models.ActivityDetails

	result.ID = request.ID

	return result, err
}

func (source jobSources) Detail(ctx context.Context, owner, id uuid.UUID) (models.ActivityDetails, error) {
	return source.Update(ctx, owner, models.UpdateActivityRequest{ID: id})
}

func (scheduler *jobScheduler) Update(_ context.Context, _ uuid.UUID, _ models.UpdateActivityRequest) error {
	scheduler.calls++

	return scheduler.mutationError
}

func (scheduler *jobScheduler) Delete(_ context.Context, _, _ uuid.UUID) error {
	scheduler.calls++

	return scheduler.mutationError
}

func TestCosmeticEditsStayDirect(t *testing.T) {
	t.Parallel()

	owner, id := uuid.New(), uuid.New()
	service := services.NewActivityJobs(jobSources{owner: owner, id: id}, nil)
	result, err := service.Update(t.Context(), owner, models.UpdateActivityRequest{
		ID: id, Body: models.ActivityPatch{Title: new("Evening ride")},
	})
	require.NoError(t, err)
	require.Equal(t, id, result.ID)
}

func TestSportEditReadsDetailAfterWorkflowHandoff(t *testing.T) {
	t.Parallel()

	owner, id := uuid.New(), uuid.New()
	starter := &jobScheduler{}
	service := services.NewActivityJobs(jobSources{owner: owner, id: id}, starter)
	result, err := service.Update(t.Context(), owner, sportEdit(id))
	require.NoError(t, err)
	require.Equal(t, id, result.ID)
	require.Equal(t, 1, starter.calls)
}

func TestMutationEnqueueFailureNeverTouchesTheRepository(t *testing.T) {
	t.Parallel()

	starter := &jobScheduler{mutationError: activity.ErrMutationInProgress}
	service := services.NewActivityJobs(nil, starter)
	_, err := service.Update(t.Context(), uuid.New(), sportEdit(uuid.New()))
	require.ErrorIs(t, err, activity.ErrMutationInProgress)
	require.ErrorIs(t, service.Delete(t.Context(), uuid.New(), uuid.New()), activity.ErrMutationInProgress)
}

func TestDeletionHandsOffWithoutAnAPIDatabaseMutation(t *testing.T) {
	t.Parallel()

	starter := &jobScheduler{}
	require.NoError(t, services.NewActivityJobs(nil, starter).Delete(t.Context(), uuid.New(), uuid.New()))
	require.Equal(t, 1, starter.calls)
}

func sportEdit(id uuid.UUID) models.UpdateActivityRequest {
	return models.UpdateActivityRequest{
		ID: id, Body: models.ActivityPatch{Sport: new(models.SportFilter(activity.SportRide))},
	}
}
