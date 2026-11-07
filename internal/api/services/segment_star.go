package services

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

func (service *Segments) SetStar(ctx context.Context, owner uuid.UUID, request models.SegmentStarRequest) (models.SegmentStar, error) {
	return service.repository.SetStar(ctx, owner, request)
}
