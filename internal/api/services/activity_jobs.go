package services

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

type ActivityWorkflowStarter interface {
	Update(context.Context, uuid.UUID, models.UpdateActivityRequest) error
	Delete(context.Context, uuid.UUID, uuid.UUID) error
	Reprocess(context.Context, activity.Replacement) error
	Rebuild(context.Context, activity.Replacement) error
}

type ActivityJobRepository interface {
	Update(context.Context, uuid.UUID, models.UpdateActivityRequest) (models.ActivityDetails, error)
	Detail(context.Context, uuid.UUID, uuid.UUID) (models.ActivityDetails, error)
	ReplacementSource(context.Context, uuid.UUID, uuid.UUID) (activity.Replacement, error)
}

type ActivityJobs struct {
	repository ActivityJobRepository
	starter    ActivityWorkflowStarter
}

func NewActivityJobs(repository ActivityJobRepository, starter ActivityWorkflowStarter) *ActivityJobs {
	return &ActivityJobs{repository: repository, starter: starter}
}

func (service *ActivityJobs) Reprocess(ctx context.Context, owner, id uuid.UUID) error {
	replacement, err := service.repository.ReplacementSource(ctx, owner, id)
	if err != nil {
		return err
	}

	return service.starter.Reprocess(ctx, replacement)
}

func (service *ActivityJobs) Rebuild(ctx context.Context, owner, id uuid.UUID) error {
	replacement, err := service.repository.ReplacementSource(ctx, owner, id)
	if err != nil {
		return err
	}

	return service.starter.Rebuild(ctx, replacement)
}
