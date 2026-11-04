package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/google/uuid"
)

type ActivityJobService interface {
	Update(context.Context, uuid.UUID, models.UpdateActivityRequest) (models.ActivityDetails, error)
	Delete(context.Context, uuid.UUID, uuid.UUID) error
	Reprocess(context.Context, uuid.UUID, uuid.UUID) error
	Rebuild(context.Context, uuid.UUID, uuid.UUID) error
}

type ActivityJobs struct{ service ActivityJobService }

func NewActivityJobs(service ActivityJobService) *ActivityJobs {
	return &ActivityJobs{service: service}
}

func accepted() *models.AcceptedResponse {
	result := &models.AcceptedResponse{CacheControl: "no-store"}
	result.Body.Accepted = true

	return result
}

func (handler *ActivityJobs) Reprocess(ctx context.Context, user identity.Principal,
	request *models.ActivityDetailRequest,
) (*models.AcceptedResponse, error) {
	if err := handler.service.Reprocess(ctx, user.ID, request.ID); err != nil {
		return nil, problem.From(err)
	}

	return accepted(), nil
}

func (handler *ActivityJobs) Rebuild(ctx context.Context, user identity.Principal,
	request *models.ActivityDetailRequest,
) (*models.AcceptedResponse, error) {
	if err := handler.service.Rebuild(ctx, user.ID, request.ID); err != nil {
		return nil, problem.From(err)
	}

	return accepted(), nil
}
