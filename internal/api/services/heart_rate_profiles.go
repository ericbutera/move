package services

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

type HeartRateProfileRepository interface {
	ListHeartRateProfiles(context.Context, uuid.UUID, models.HeartRateProfilesRequest) (models.HeartRateProfiles, error)
	SaveHeartRateProfile(context.Context, uuid.UUID, activity.HeartRateProfile) error
}

type HeartRateProfiles struct{ repository HeartRateProfileRepository }

func NewHeartRateProfiles(repository HeartRateProfileRepository) *HeartRateProfiles {
	return &HeartRateProfiles{repository: repository}
}

func (service *HeartRateProfiles) List(ctx context.Context, owner uuid.UUID,
	request models.HeartRateProfilesRequest,
) (models.HeartRateProfiles, error) {
	prepared, err := request.Prepare()
	if err != nil {
		return models.HeartRateProfiles{}, err
	}

	return service.repository.ListHeartRateProfiles(ctx, owner, prepared)
}

func (service *HeartRateProfiles) Save(ctx context.Context, owner uuid.UUID,
	request models.SaveHeartRateProfileRequest,
) (models.HeartRateProfile, error) {
	profile, err := request.Prepare()
	if err != nil {
		return models.HeartRateProfile{}, err
	}

	if err := service.repository.SaveHeartRateProfile(ctx, owner, profile); err != nil {
		return models.HeartRateProfile{}, err
	}

	return request.Body, nil
}
