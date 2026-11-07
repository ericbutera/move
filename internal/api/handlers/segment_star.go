package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
)

func (handler *Segments) SetStar(ctx context.Context, user identity.Principal, request *models.SegmentStarRequest) (*models.SegmentStarResponse, error) {
	result, err := handler.service.SetStar(ctx, user.ID, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.SegmentStarResponse{CacheControl: "no-store", Body: result}, nil
}
