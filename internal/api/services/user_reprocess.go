package services

import (
	"context"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

type UserReprocessRepository interface {
	UserReprocessCount(context.Context, uuid.UUID, time.Time) (int, error)
}

type UserReprocessEngine interface {
	ReprocessUserActivities(context.Context, activity.UserReprocessScope) error
	UserReprocessStatus(context.Context, uuid.UUID) (activity.UserReprocessStatus, error)
}

type UserReprocess struct {
	repository UserReprocessRepository
	engine     UserReprocessEngine
}

func NewUserReprocess(repository UserReprocessRepository, engine UserReprocessEngine) *UserReprocess {
	return &UserReprocess{repository: repository, engine: engine}
}

func (service *UserReprocess) Start(ctx context.Context, actor uuid.UUID,
	request models.UserReprocessRequest,
) error {
	request, err := request.Prepare()
	if err != nil {
		return err
	}

	before := time.Now().UTC()

	total, err := service.repository.UserReprocessCount(ctx, request.UserID, before)
	if err != nil {
		return err
	}

	return service.engine.ReprocessUserActivities(ctx, activity.UserReprocessScope{
		UserID: request.UserID, RequestedBy: actor, Before: before, Total: total,
	})
}

func (service *UserReprocess) Status(ctx context.Context,
	request models.UserReprocessRequest,
) (models.UserReprocessStatus, error) {
	request, err := request.Prepare()
	if err != nil {
		return models.UserReprocessStatus{}, err
	}

	if _, err := service.repository.UserReprocessCount(ctx, request.UserID, time.Now().UTC()); err != nil {
		return models.UserReprocessStatus{}, err
	}

	result, err := service.engine.UserReprocessStatus(ctx, request.UserID)

	return models.UserReprocessStatus(result), err
}
