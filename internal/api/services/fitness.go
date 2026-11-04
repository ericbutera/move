package services

import (
	"context"
	"errors"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

type FitnessRepository interface {
	History(context.Context, uuid.UUID, models.FitnessRequest, time.Time) (models.FitnessHistory, error)
	InvalidateOwner(context.Context, uuid.UUID) error
	RecordRebuildFailure(context.Context, uuid.UUID, string) error
}

type FitnessWorkflowStarter interface {
	RebuildFitness(context.Context, uuid.UUID) error
}

type Fitness struct {
	repository FitnessRepository
	starter    FitnessWorkflowStarter
}

func NewFitness(repository FitnessRepository, starter FitnessWorkflowStarter) *Fitness {
	return &Fitness{repository: repository, starter: starter}
}

func (service *Fitness) History(ctx context.Context,
	owner uuid.UUID, request models.FitnessRequest,
) (models.FitnessHistory, error) {
	return service.repository.History(ctx, owner, request, time.Now().UTC())
}

func (service *Fitness) Rebuild(ctx context.Context, owner uuid.UUID) error {
	if err := service.repository.InvalidateOwner(ctx, owner); err != nil {
		return err
	}

	if err := service.starter.RebuildFitness(ctx, owner); err != nil {
		return errors.Join(err, service.repository.RecordRebuildFailure(ctx,
			owner, "Fitness history could not be queued. Try rebuilding again."))
	}

	return nil
}
