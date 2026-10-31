package api

import (
	"context"

	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

// forOwner adapts authenticated handlers once, keeping identity checks out of each endpoint.
func forOwner[I, O any](
	authentication *auth.Service, handler func(context.Context, uuid.UUID, *I) (*O, error),
) func(context.Context, *I) (*O, error) {
	return func(ctx context.Context, input *I) (*O, error) {
		identity, err := requestIdentity(ctx)
		if err != nil {
			return nil, problem(err)
		}

		owner, err := resolveOwner(ctx, authentication, identity)
		if err != nil {
			return nil, problem(err)
		}

		output, err := handler(ctx, owner, input)
		if err != nil {
			return nil, problem(err)
		}

		return output, nil
	}
}

type ownerHTTPHandler struct {
	authentication *auth.Service
	handler        func(*echo.Context, uuid.UUID) error
}

func forOwnerHTTP(authentication *auth.Service, handler func(*echo.Context, uuid.UUID) error) echo.HandlerFunc {
	return (&ownerHTTPHandler{authentication: authentication, handler: handler}).serve
}

func (adapter *ownerHTTPHandler) serve(ctx *echo.Context) error {
	identity, ok := ctx.Get(identityEchoKey).(auth.Identity)
	if !ok {
		return auth.ErrUnauthenticated
	}

	request := ctx.Request()

	owner, err := resolveOwner(request.Context(), adapter.authentication, identity)
	if err != nil {
		return err
	}

	return adapter.handler(ctx, owner)
}
