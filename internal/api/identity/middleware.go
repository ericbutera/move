package identity

import (
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/ericbutera/move/internal/auth"
	"github.com/labstack/echo/v5"
)

const (
	authorizationHeader   = "Authorization"
	forwardedAccessHeader = "X-Forwarded-Access-Token"
	bearerScheme          = "Bearer"
	EchoKey               = "authenticated_identity"
)

func RequireBearer(service *auth.Service) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx *echo.Context) error {
			request := ctx.Request()

			identity, err := authenticateRequest(request, service)
			if err != nil {
				return err
			}

			ctx.Set(EchoKey, identity)

			return next(ctx)
		}
	}
}

func (handler *Middleware) Authenticate(ctx huma.Context, next func(huma.Context)) {
	identity, err := authenticateRequest(humaecho.Unwrap(ctx).Request(), handler.service)
	if err != nil {
		problem.Write(handler.api, ctx, err)

		return
	}

	ctx.SetHeader("Cache-Control", "no-store")
	next(huma.WithValue(ctx, identityContextKey{}, identity))
}

func authenticateRequest(request *http.Request, service *auth.Service) (auth.Identity, error) {
	if service == nil {
		return auth.Identity{}, auth.ErrUnauthenticated
	}

	if request.Header.Get(authorizationHeader) == "" {
		return service.Authenticate(request.Context(), request.Header.Get(forwardedAccessHeader))
	}

	parts := strings.Fields(request.Header.Get(authorizationHeader))
	if len(parts) != 2 || !strings.EqualFold(parts[0], bearerScheme) {
		return auth.Identity{}, auth.ErrUnauthenticated
	}

	return service.Authenticate(request.Context(), parts[1])
}

// Middleware shares bearer authentication and owner resolution across route groups.
type Middleware struct {
	service *auth.Service
	api     huma.API
}

func NewMiddleware(contract huma.API, service *auth.Service) *Middleware {
	return &Middleware{service: service, api: contract}
}

func Secure(operation *huma.Operation) {
	operation.Security = []map[string][]string{{"bearer": {}}}
}
