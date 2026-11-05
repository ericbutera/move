package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
)

func (handler *Segments) Rebuild(ctx context.Context, user identity.Principal,
	request *models.SegmentRequest,
) (*models.SegmentResponse, error) {
	saved, err := handler.service.Rebuild(ctx, user.ID, request.ID)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.SegmentResponse{CacheControl: "no-store", Body: saved}, nil
}
