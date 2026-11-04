package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
)

type PreferenceService interface {
	Update(context.Context, uuid.UUID, models.UpdatePreferencesRequest) (auth.User, error)
}

type Preferences struct{ service PreferenceService }

func NewPreferences(service PreferenceService) *Preferences { return &Preferences{service: service} }

func (handler *Preferences) Update(ctx context.Context, user identity.Principal,
	request *models.UpdatePreferencesRequest,
) (*models.ProfileResponse, error) {
	result, err := handler.service.Update(ctx, user.ID, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ProfileResponse{CacheControl: "no-store", Body: models.NewProfile(result)}, nil
}
