package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/auth"
)

func RegisterPreferences(contract huma.API, service handlers.PreferenceService, authentication *auth.Service) {
	handler := handlers.NewPreferences(service)
	access := identity.NewMiddleware(contract, authentication)
	group := huma.NewGroup(contract)
	group.UseMiddleware(access.Authenticate, access.AuthorizeUser)
	group.UseSimpleModifier(identity.Secure)
	huma.Register(group, huma.Operation{
		OperationID: "updatePreferences", Method: http.MethodPatch, Path: "/account/preferences",
		Summary: "Save your display units", Tags: []string{"Account"}, Errors: []int{401, 403, 422},
	}, identity.ForUser(handler.Update))
}
