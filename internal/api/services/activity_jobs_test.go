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

	calls       int
	refreshes   int
	replacement activity.Replacement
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

func (source jobSources) Delete(ctx context.Context, owner, id uuid.UUID) error {
	_, err := source.ReplacementSource(ctx, owner, id)

	return err
}

func TestActivityEditsDoNotFanOutIntoFitnessRebuilds(t *testing.T) {
	t.Parallel()

	owner, id := uuid.New(), uuid.New()
	starter := &jobScheduler{}
	service := services.NewActivityJobs(jobSources{owner: owner, id: id}, starter)
	_, err := service.Update(t.Context(), owner, models.UpdateActivityRequest{
		ID: id, Body: models.ActivityPatch{Title: new("Evening ride")},
	})
	require.NoError(t, err)
	require.Zero(t, starter.calls)
	_, err = service.Update(t.Context(), owner, models.UpdateActivityRequest{
		ID: id, Body: models.ActivityPatch{Sport: new(models.SportFilter(activity.SportRide))},
	})
	require.NoError(t, err)
	require.Equal(t, 1, starter.calls, "a sport edit starts only one activity analysis")
	require.NoError(t, service.Delete(t.Context(), owner, id))
	require.Equal(t, 1, starter.calls, "deletion does not reprocess the deleted activity")
	require.Equal(t, 1, starter.refreshes, "deletion refreshes surviving segment history")
}

func (scheduler *jobScheduler) RefreshSegments(_ context.Context, _ uuid.UUID) error {
	scheduler.refreshes++

	return nil
}
