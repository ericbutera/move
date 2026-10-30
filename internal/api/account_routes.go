package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/account"
	"github.com/ericbutera/move/internal/auth"
)

type AccountService interface {
	Status(context.Context, auth.User) (account.Status, error)
	Connect(context.Context, auth.User, string) (account.Launch, error)
	Finish(context.Context, auth.User, account.Callback) (account.Connection, error)
	Disconnect(context.Context, auth.User) error
}

type accountHandler struct {
	service        AccountService
	authentication *auth.Service
}

func registerAccountRoutes(contract huma.API, options Options) {
	handler := &accountHandler{service: options.Account, authentication: options.Auth}
	identity := &authHandler{service: options.Auth, api: contract}
	group := huma.NewGroup(contract, "/account/strava")
	group.UseMiddleware(identity.authenticate)
	group.UseSimpleModifier(secureOperation)

	errors := []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusServiceUnavailable}

	huma.Register(group, huma.Operation{
		OperationID: "getStravaConnection", Method: http.MethodGet, Path: "",
		Summary: "Read the user's saved Strava connection", Tags: []string{"Account"}, Errors: errors,
	}, handler.status)
	huma.Register(group, huma.Operation{
		OperationID: "connectStrava", Method: http.MethodPost, Path: "/connect",
		Summary: "Open Strava to connect the signed-in account", Tags: []string{"Account"},
		Errors: append(append([]int{}, errors...), http.StatusConflict),
	}, handler.connect)
	huma.Register(group, huma.Operation{
		OperationID: "disconnectStrava", Method: http.MethodDelete, Path: "",
		Summary: "Deactivate locally before unlinking Strava", Tags: []string{"Account"},
		DefaultStatus: http.StatusNoContent, Errors: errors,
	}, handler.disconnect)

	huma.Register(group, huma.Operation{
		OperationID: "stravaCallback", Method: http.MethodGet, Path: "/callback",
		Summary: "Finish connecting Strava and return to the account page", Tags: []string{"Account"},
		DefaultStatus: http.StatusSeeOther, Errors: errors,
	}, handler.callback)
}
