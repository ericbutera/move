package identity

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
)

type (
	identityContextKey struct{}
	ownerContextKey    struct{}
)

func Request(ctx context.Context) (auth.Identity, error) {
	identity, ok := ctx.Value(identityContextKey{}).(auth.Identity)
	if !ok {
		return auth.Identity{}, auth.ErrUnauthenticated
	}

	return identity, nil
}

type Principal struct {
	ID      uuid.UUID
	Profile auth.User
}

func Owner(ctx context.Context) (Principal, error) {
	owner, ok := ctx.Value(ownerContextKey{}).(Principal)
	if !ok {
		return Principal{}, auth.ErrUnauthenticated
	}

	return owner, nil
}

func resolveOwner(ctx context.Context, service *auth.Service, identity auth.Identity) (Principal, error) {
	current, err := service.CurrentUser(ctx, identity)
	if err != nil {
		return Principal{}, err
	}

	user, ok := current.Get()
	if !ok {
		return Principal{}, auth.ErrUnauthenticated
	}

	id, err := uuid.Parse(user.PID)
	if err != nil {
		return Principal{}, err
	}

	return Principal{ID: id, Profile: user}, nil
}

func (handler *Middleware) AuthorizeOwner(ctx huma.Context, next func(huma.Context)) {
	identity, err := Request(ctx.Context())
	if err != nil {
		problem.Write(handler.api, ctx, err)

		return
	}

	ownerID, err := resolveOwner(ctx.Context(), handler.service, identity)
	if err != nil {
		problem.Write(handler.api, ctx, err)

		return
	}

	next(huma.WithValue(ctx, ownerContextKey{}, ownerID))
}
