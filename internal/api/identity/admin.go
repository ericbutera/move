package identity

import (
	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/ericbutera/move/internal/auth"
)

// AuthorizeAdmin requires the server-owned role after normal enabled-account authorization.
func (handler *Middleware) AuthorizeAdmin(ctx huma.Context, next func(huma.Context)) {
	principal, err := User(ctx.Context())
	if err != nil {
		problem.Write(handler.api, ctx, err)

		return
	}

	if !principal.Profile.IsAdmin {
		problem.Write(handler.api, ctx, auth.ErrAccessDenied)

		return
	}

	next(ctx)
}
