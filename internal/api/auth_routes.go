package api

import (
	"github.com/ericbutera/move/internal/auth"
	"github.com/labstack/echo/v5"
)

const (
	authPrefix       = "/auth"
	currentUserRoute = "/current"
	identityRoute    = "/identity"
)

type authHandler struct{ service *auth.Service }

func registerAuthRoutes(server *echo.Echo, service *auth.Service) {
	handler := &authHandler{service: service}
	group := server.Group(apiPrefix+authPrefix, requireBearer(service))
	group.GET(currentUserRoute, handler.current)
	group.POST(identityRoute, handler.synchronize)
}
