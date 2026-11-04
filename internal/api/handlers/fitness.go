package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/google/uuid"
)

type FitnessService interface {
	History(context.Context, uuid.UUID, models.FitnessRequest) (models.FitnessHistory, error)
	Rebuild(context.Context, uuid.UUID) error
}

type Fitness struct{ service FitnessService }

func NewFitness(service FitnessService) *Fitness { return &Fitness{service: service} }

func (handler *Fitness) History(ctx context.Context, user identity.Principal,
	request *models.FitnessRequest,
) (*models.FitnessResponse, error) {
	result, err := handler.service.History(ctx, user.ID, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.FitnessResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *Fitness) Rebuild(ctx context.Context, user identity.Principal,
	_ *struct{},
) (*models.AcceptedResponse, error) {
	if err := handler.service.Rebuild(ctx, user.ID); err != nil {
		return nil, problem.From(err)
	}

	return accepted(), nil
}
