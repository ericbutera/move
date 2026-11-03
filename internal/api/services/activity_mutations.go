package services

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

func (service *Activities) Update(ctx context.Context, owner uuid.UUID,
	request models.UpdateActivityRequest,
) (models.ActivityDetails, error) {
	return service.repository.Update(ctx, owner, request)
}

func (service *Activities) Delete(ctx context.Context, owner, id uuid.UUID) error {
	return service.repository.Delete(ctx, owner, id)
}
