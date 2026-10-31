package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/ericbutera/move/internal/auth"
)

func (handler *Auth) Current(
	ctx context.Context, claims auth.Identity, _ *models.EmptyRequest,
) (*models.CurrentProfileResponse, error) {
	user, err := handler.service.CurrentUser(ctx, claims)
	if err != nil {
		return nil, problem.From(err)
	}

	response := &models.CurrentProfileResponse{CacheControl: "no-store"}

	if profile, ok := user.Get(); ok {
		mapped := models.NullableProfile{Profile: models.NewProfile(profile)}
		response.Body = &mapped
	}

	return response, nil
}

func (handler *Auth) Synchronize(
	ctx context.Context, claims auth.Identity, _ *models.EmptyRequest,
) (*models.ProfileResponse, error) {
	user, err := handler.service.Synchronize(ctx, claims)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ProfileResponse{CacheControl: "no-store", Body: models.NewProfile(user)}, nil
}

type Auth struct{ service *auth.Service }

func NewAuth(service *auth.Service) *Auth { return &Auth{service: service} }
