package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
)

func (handler *Activities) Map(ctx context.Context, user identity.Principal,
	request *models.ActivityDetailRequest,
) (*models.ActivityMapResponse, error) {
	result, err := handler.service.Map(ctx, user.ID, request.ID)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ActivityMapResponse{CacheControl: "no-store", Body: result}, nil
}
