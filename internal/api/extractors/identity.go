package extractors

import (
	"github.com/ericbutera/move/internal/auth"
	"github.com/labstack/echo/v5"
)

const identityContextKey = "authenticated_identity"

// SetIdentity stores the identity verified by bearer middleware.
func SetIdentity(ctx *echo.Context, identity auth.Identity) {
	ctx.Set(identityContextKey, identity)
}

// Identity extracts the verified identity without requiring a synchronized Move profile.
func Identity(ctx *echo.Context) (auth.Identity, error) {
	identity, ok := ctx.Get(identityContextKey).(auth.Identity)
	if !ok {
		return auth.Identity{}, auth.ErrUnauthenticated
	}

	return identity, nil
}
