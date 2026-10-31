package identity

import (
	"context"

	"github.com/ericbutera/move/internal/api/problem"
	"github.com/ericbutera/move/internal/auth"
	"github.com/labstack/echo/v5"
)

// ForOwner injects the principal already resolved by AuthorizeOwner.
func ForOwner[I, O any](
	endpoint func(context.Context, Principal, *I) (*O, error),
) func(context.Context, *I) (*O, error) {
	return extract(Owner, endpoint)
}

// ForIdentity injects verified claims for profile reads and synchronization.
func ForIdentity[I, O any](
	endpoint func(context.Context, auth.Identity, *I) (*O, error),
) func(context.Context, *I) (*O, error) {
	return extract(Request, endpoint)
}

func extract[V, I, O any](
	resolve func(context.Context) (V, error), endpoint func(context.Context, V, *I) (*O, error),
) func(context.Context, *I) (*O, error) {
	return func(ctx context.Context, input *I) (*O, error) {
		value, err := resolve(ctx)
		if err != nil {
			return nil, problem.From(err)
		}

		return endpoint(ctx, value, input)
	}
}

// ForEchoOwner shares owner resolution for native streaming handlers.
func ForEchoOwner(service *auth.Service, endpoint func(*echo.Context, Principal) error) echo.HandlerFunc {
	return func(ctx *echo.Context) error {
		claims, ok := ctx.Get(EchoKey).(auth.Identity)
		if !ok {
			return auth.ErrUnauthenticated
		}

		owner, err := resolveOwner(ctx.Request().Context(), service, claims)
		if err != nil {
			return err
		}

		return endpoint(ctx, owner)
	}
}
