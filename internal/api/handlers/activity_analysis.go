package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
)

func (handler *Activities) Analysis(ctx context.Context, user identity.Principal,
	request *models.AnalysisRequest,
) (*models.ActivityAnalysisResponse, error) {
	prepared, err := request.Prepare()
	if err != nil {
		return nil, problem.From(err)
	}

	result, err := handler.service.Analysis(ctx, user.ID, prepared)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ActivityAnalysisResponse{CacheControl: "no-store", Body: result}, nil
}
