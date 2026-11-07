package services

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

func (service *Admin) Activities(ctx context.Context, request models.AdminActivitiesRequest) (models.AdminActivitiesPage, error) {
	prepared, err := request.Prepare()
	if err != nil {
		return models.AdminActivitiesPage{}, err
	}

	request.ListParams = prepared

	return service.repository.Activities(ctx, request)
}

func (service *Admin) Activity(ctx context.Context, id uuid.UUID) (models.AdminActivity, error) {
	return service.repository.Activity(ctx, id)
}

func (service *Admin) ReprocessActivity(ctx context.Context, id uuid.UUID) error {
	row, err := service.repository.Activity(ctx, id)
	if err != nil {
		return err
	}

	return service.jobs.Reprocess(ctx, row.UserID, row.ID)
}

func (service *Admin) RebuildActivity(ctx context.Context, id uuid.UUID) error {
	row, err := service.repository.Activity(ctx, id)
	if err != nil {
		return err
	}

	return service.jobs.Rebuild(ctx, row.UserID, row.ID)
}

func (service *Admin) DeleteActivity(ctx context.Context, id uuid.UUID) error {
	row, err := service.repository.Activity(ctx, id)
	if err != nil {
		return err
	}

	return service.jobs.Delete(ctx, row.UserID, row.ID)
}
