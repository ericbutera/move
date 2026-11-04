// Package strava registers the account connection endpoints for Strava.
package strava

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	handlers "github.com/ericbutera/move/internal/api/handlers/account/strava"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/auth"
)

func Register(contract huma.API, service handlers.Service, authentication *auth.Service) {
	handler := handlers.New(service, contract)
	access := identity.NewMiddleware(contract, authentication)
	group := huma.NewGroup(contract, "/account/strava")
	group.UseMiddleware(access.Authenticate, access.AuthorizeUser, handler.RequireAvailable)
	group.UseSimpleModifier(identity.Secure)

	errors := []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusServiceUnavailable}

	huma.Register(group, huma.Operation{
		OperationID: "getStravaConnection", Method: http.MethodGet, Path: "",
		Summary: "Read the user's saved Strava connection", Tags: []string{"Account"}, Errors: errors,
	}, identity.ForUser(handler.Status))
	huma.Register(group, huma.Operation{
		OperationID: "connectStrava", Method: http.MethodPost, Path: "/connect",
		Summary: "Open Strava to connect the signed-in account", Tags: []string{"Account"},
		Errors: append(append([]int{}, errors...), http.StatusConflict),
	}, identity.ForUser(handler.Connect))
	huma.Register(group, huma.Operation{
		OperationID: "disconnectStrava", Method: http.MethodDelete, Path: "",
		Summary: "Disconnect Strava while keeping imported activities", Tags: []string{"Account"},
		DefaultStatus: http.StatusNoContent, Errors: errors,
	}, identity.ForUser(handler.Disconnect))

	huma.Register(group, huma.Operation{
		OperationID: "stravaCallback", Method: http.MethodGet, Path: "/callback",
		Summary: "Finish connecting Strava and return to the account page", Tags: []string{"Account"},
		DefaultStatus: http.StatusSeeOther, Errors: errors,
	}, identity.ForUser(handler.Callback))
}
