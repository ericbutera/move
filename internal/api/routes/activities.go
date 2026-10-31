// Package routes registers browser contracts, middleware and named HTTP endpoints.
package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/auth"
)

func RegisterActivities(contract huma.API, service handlers.ActivityService, authentication *auth.Service) {
	handler := handlers.NewActivities(service)
	access := identity.NewMiddleware(contract, authentication)
	group := huma.NewGroup(contract)
	group.UseMiddleware(access.Authenticate, access.AuthorizeOwner)
	group.UseSimpleModifier(identity.Secure)

	errors := []int{
		http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
		http.StatusNotFound, http.StatusServiceUnavailable, http.StatusNotAcceptable,
	}
	huma.Register(group, huma.Operation{
		OperationID: "listActivities", Method: http.MethodGet, Path: "/activities",
		Summary: "Read a bounded page of saved activity metadata", Tags: []string{"Activities"}, Errors: errors,
	}, identity.ForOwner(handler.List))
}
