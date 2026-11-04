package services

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
)

type PreferenceRepository interface {
	SetUnitSystem(context.Context, uuid.UUID, string) (auth.User, error)
}

type Preferences struct{ repository PreferenceRepository }

func NewPreferences(repository PreferenceRepository) *Preferences {
	return &Preferences{repository: repository}
}

func (service *Preferences) Update(ctx context.Context, owner uuid.UUID,
	request models.UpdatePreferencesRequest,
) (auth.User, error) {
	return service.repository.SetUnitSystem(ctx, owner, request.Body.UnitSystem)
}
