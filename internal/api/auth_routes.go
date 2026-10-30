package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/auth"
)

const (
	authPrefix       = "/auth"
	currentUserRoute = "/current"
	identityRoute    = "/identity"
)

type authHandler struct {
	service *auth.Service
	api     huma.API
}

func registerAuthRoutes(contract huma.API, service *auth.Service) {
	handler := &authHandler{service: service, api: contract}
	group := huma.NewGroup(contract, authPrefix)
	group.UseMiddleware(handler.authenticate)
	group.UseSimpleModifier(secureOperation)

	huma.Register(group, huma.Operation{
		OperationID: "getCurrentProfile", Method: http.MethodGet,
		Path: currentUserRoute, Summary: "Read the existing owner profile", Tags: []string{"Identity"},
		Errors: []int{http.StatusUnauthorized, http.StatusForbidden},
	}, handler.current)
	huma.Register(group, huma.Operation{
		OperationID: "synchronizeIdentity", Method: http.MethodPost,
		Path: identityRoute, Summary: "Synchronize the profile from verified identity", Tags: []string{"Identity"},
		Errors: []int{http.StatusUnauthorized, http.StatusForbidden},
	}, handler.synchronize)
}

func secureOperation(operation *huma.Operation) {
	operation.Security = []map[string][]string{{"bearer": {}}}
}
