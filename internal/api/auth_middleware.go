package api

import (
	"net/http"
	"strings"

	"github.com/ericbutera/move/internal/api/extractors"
	"github.com/ericbutera/move/internal/auth"
	"github.com/labstack/echo/v5"
)

const (
	authorizationHeader   = "Authorization"
	forwardedAccessHeader = "X-Forwarded-Access-Token"
	bearerScheme          = "Bearer"
)

func requireBearer(service *auth.Service) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx *echo.Context) error {
			identity, err := authenticateRequest(ctx.Request(), service)
			if err != nil {
				return err
			}

			extractors.SetIdentity(ctx, identity)

			return next(ctx)
		}
	}
}

func authenticateRequest(request *http.Request, service *auth.Service) (auth.Identity, error) {
	if request.Header.Get(authorizationHeader) == "" {
		return service.Authenticate(request.Context(), request.Header.Get(forwardedAccessHeader))
	}

	parts := strings.Fields(request.Header.Get(authorizationHeader))
	if len(parts) != 2 || !strings.EqualFold(parts[0], bearerScheme) {
		return auth.Identity{}, auth.ErrUnauthenticated
	}

	return service.Authenticate(request.Context(), parts[1])
}
