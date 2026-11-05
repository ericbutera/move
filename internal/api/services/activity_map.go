package services

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

func (service *Activities) Map(ctx context.Context, owner, id uuid.UUID) (models.ActivityMap, error) {
	return service.repository.Map(ctx, owner, id)
}
