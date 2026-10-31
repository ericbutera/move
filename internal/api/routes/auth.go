package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/auth"
)

const (
	authPrefix       = "/auth"
	currentUserRoute = "/current"
	identityRoute    = "/identity"
)

func RegisterAuth(contract huma.API, service *auth.Service) {
	handler := handlers.NewAuth(service)
	group := huma.NewGroup(contract, authPrefix)
	access := identity.NewMiddleware(contract, service)
	group.UseMiddleware(access.Authenticate)
	group.UseSimpleModifier(identity.Secure)

	// Profile reads never provision or repair the signed-in user.
	huma.Register(group, huma.Operation{
		OperationID: "getCurrentProfile", Method: http.MethodGet,
		Path: currentUserRoute, Summary: "Read the existing user profile", Tags: []string{"Identity"},
		Errors: []int{http.StatusUnauthorized, http.StatusForbidden},
	}, identity.ForIdentity(handler.Current))

	// Explicit synchronization creates or updates the profile from the verified issuer and subject.
	huma.Register(group, huma.Operation{
		OperationID: "synchronizeIdentity", Method: http.MethodPost,
		Path: identityRoute, Summary: "Synchronize the profile from verified identity", Tags: []string{"Identity"},
		Errors: []int{http.StatusUnauthorized, http.StatusForbidden},
	}, identity.ForIdentity(handler.Synchronize))
}
