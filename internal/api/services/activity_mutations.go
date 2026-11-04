package services

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

func (service *ActivityJobs) Update(ctx context.Context, owner uuid.UUID,
	request models.UpdateActivityRequest,
) (models.ActivityDetails, error) {
	if request.Body.Sport == nil {
		return service.repository.Update(ctx, owner, request)
	}

	if err := service.starter.Update(ctx, owner, request); err != nil {
		return models.ActivityDetails{}, err
	}

	return service.repository.Detail(ctx, owner, request.ID)
}

func (service *ActivityJobs) Delete(ctx context.Context, owner, id uuid.UUID) error {
	return service.starter.Delete(ctx, owner, id)
}
