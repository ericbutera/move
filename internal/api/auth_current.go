package api

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
)

func (handler *authHandler) current(
	ctx context.Context, _ *models.EmptyRequest,
) (*models.CurrentProfileResponse, error) {
	identity, err := requestIdentity(ctx)
	if err != nil {
		return nil, problem(err)
	}

	user, err := handler.service.CurrentUser(ctx, identity)
	if err != nil {
		return nil, problem(err)
	}

	response := &models.CurrentProfileResponse{CacheControl: "no-store"}

	if profile, ok := user.Get(); ok {
		mapped := models.NullableProfile{Profile: models.NewProfile(profile)}
		response.Body = &mapped
	}

	return response, nil
}

func (handler *authHandler) synchronize(ctx context.Context, _ *models.EmptyRequest) (*models.ProfileResponse, error) {
	identity, err := requestIdentity(ctx)
	if err != nil {
		return nil, problem(err)
	}

	user, err := handler.service.Synchronize(ctx, identity)
	if err != nil {
		return nil, problem(err)
	}

	return &models.ProfileResponse{CacheControl: "no-store", Body: models.NewProfile(user)}, nil
}
