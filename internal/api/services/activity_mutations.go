package services

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

func (service *ActivityJobs) Update(ctx context.Context, owner uuid.UUID,
	request models.UpdateActivityRequest,
) (models.ActivityDetails, error) {
	result, err := service.repository.Update(ctx, owner, request)
	if err != nil {
		return result, err
	}

	if request.Body.Sport != nil {
		source, err := service.repository.ReplacementSource(ctx, owner, request.ID)
		if err != nil {
			return result, err
		}

		if err := service.starter.Rebuild(ctx, source); err != nil {
			return result, err
		}
	}

	return result, nil
}

func (service *ActivityJobs) Delete(ctx context.Context, owner, id uuid.UUID) error {
	if err := service.repository.Delete(ctx, owner, id); err != nil {
		return err
	}

	return service.starter.RefreshSegments(ctx, owner)
}
