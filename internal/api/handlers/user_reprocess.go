package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/google/uuid"
)

type UserReprocessService interface {
	Start(context.Context, uuid.UUID, models.UserReprocessRequest) error
	Status(context.Context, models.UserReprocessRequest) (models.UserReprocessStatus, error)
}

type UserReprocess struct{ service UserReprocessService }

func NewUserReprocess(service UserReprocessService) *UserReprocess {
	return &UserReprocess{service: service}
}

func (handler *UserReprocess) Start(ctx context.Context, user identity.Principal,
	request *models.UserReprocessRequest,
) (*models.AcceptedResponse, error) {
	if err := handler.service.Start(ctx, user.ID, *request); err != nil {
		return nil, problem.From(err)
	}

	return accepted(), nil
}

func (handler *UserReprocess) Status(ctx context.Context, _ identity.Principal,
	request *models.UserReprocessRequest,
) (*models.UserReprocessResponse, error) {
	result, err := handler.service.Status(ctx, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.UserReprocessResponse{CacheControl: "no-store", Body: result}, nil
}
