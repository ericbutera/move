package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
)

func (handler *ActivityJobs) Update(ctx context.Context, user identity.Principal,
	request *models.UpdateActivityRequest,
) (*models.ActivityDetailResponse, error) {
	prepared, err := request.Prepare()
	if err != nil {
		return nil, problem.From(err)
	}

	result, err := handler.service.Update(ctx, user.ID, prepared)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ActivityDetailResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *ActivityJobs) Delete(ctx context.Context, user identity.Principal,
	request *models.ActivityDetailRequest,
) (*models.ActivityDeleteResponse, error) {
	if err := handler.service.Delete(ctx, user.ID, request.ID); err != nil {
		return nil, problem.From(err)
	}

	return &models.ActivityDeleteResponse{CacheControl: "no-store"}, nil
}
