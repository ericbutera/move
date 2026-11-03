package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
)

func (handler *Activities) Analysis(ctx context.Context, user identity.Principal,
	request *models.ActivityDetailRequest,
) (*models.ActivityAnalysisResponse, error) {
	result, err := handler.service.Analysis(ctx, user.ID, request.ID)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ActivityAnalysisResponse{CacheControl: "no-store", Body: result}, nil
}
