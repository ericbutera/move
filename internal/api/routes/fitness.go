package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/auth"
)

func RegisterFitness(contract huma.API, service handlers.FitnessService,
	authentication *auth.Service,
) {
	handler := handlers.NewFitness(service)
	access := identity.NewMiddleware(contract, authentication)
	group := huma.NewGroup(contract)
	group.UseMiddleware(access.Authenticate, access.AuthorizeUser)
	group.UseSimpleModifier(identity.Secure)
	huma.Register(group, huma.Operation{
		OperationID: "getFitness", Method: http.MethodGet, Path: "/fitness",
		Summary: "Read your fitness and freshness history", Tags: []string{"Fitness"}, Errors: []int{400, 401, 403},
	}, identity.ForUser(handler.History))
	huma.Register(group, huma.Operation{
		OperationID: "rebuildFitness", Method: http.MethodPost, Path: "/fitness/rebuild",
		Summary: "Rebuild fitness from your saved activities", Tags: []string{"Fitness"}, DefaultStatus: http.StatusAccepted,
		Errors: []int{401, 403},
	}, identity.ForUser(handler.Rebuild))
}
