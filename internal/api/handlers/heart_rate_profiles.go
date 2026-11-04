package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/google/uuid"
)

type HeartRateProfileService interface {
	List(context.Context, uuid.UUID, models.HeartRateProfilesRequest) (models.HeartRateProfiles, error)
	Save(context.Context, uuid.UUID, models.SaveHeartRateProfileRequest) (models.HeartRateProfile, error)
}

type HeartRateProfiles struct{ service HeartRateProfileService }

func NewHeartRateProfiles(service HeartRateProfileService) *HeartRateProfiles {
	return &HeartRateProfiles{service: service}
}

func (handler *HeartRateProfiles) List(ctx context.Context, user identity.Principal,
	request *models.HeartRateProfilesRequest,
) (*models.HeartRateProfilesResponse, error) {
	result, err := handler.service.List(ctx, user.ID, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.HeartRateProfilesResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *HeartRateProfiles) Save(ctx context.Context, user identity.Principal,
	request *models.SaveHeartRateProfileRequest,
) (*models.HeartRateProfileResponse, error) {
	result, err := handler.service.Save(ctx, user.ID, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.HeartRateProfileResponse{CacheControl: "no-store", Body: result}, nil
}
