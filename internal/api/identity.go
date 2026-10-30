package api

import (
	"context"

	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
)

type (
	identityContextKey struct{}
	ownerContextKey    struct{}
)

func requestIdentity(ctx context.Context) (auth.Identity, error) {
	identity, ok := ctx.Value(identityContextKey{}).(auth.Identity)
	if !ok {
		return auth.Identity{}, auth.ErrUnauthenticated
	}

	return identity, nil
}

func requestOwner(ctx context.Context) (uuid.UUID, error) {
	owner, ok := ctx.Value(ownerContextKey{}).(uuid.UUID)
	if !ok {
		return uuid.Nil, auth.ErrUnauthenticated
	}

	return owner, nil
}

func resolveOwner(ctx context.Context, service *auth.Service, identity auth.Identity) (uuid.UUID, error) {
	current, err := service.CurrentUser(ctx, identity)
	if err != nil {
		return uuid.Nil, err
	}

	user, ok := current.Get()
	if !ok {
		return uuid.Nil, auth.ErrUnauthenticated
	}

	return uuid.Parse(user.PID)
}
