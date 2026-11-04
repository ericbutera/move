package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/auth"
)

func RegisterActivityJobs(contract huma.API, service handlers.ActivityJobService, authentication *auth.Service) {
	handler := handlers.NewActivityJobs(service)
	access := identity.NewMiddleware(contract, authentication)
	group := huma.NewGroup(contract)
	group.UseMiddleware(access.Authenticate, access.AuthorizeUser)
	group.UseSimpleModifier(identity.Secure)

	huma.Register(group, huma.Operation{
		OperationID: "updateActivity", Method: http.MethodPatch, Path: "/activities/{id}",
		Summary: "Edit your activity", Tags: []string{"Activities"}, Errors: []int{400, 401, 403, 404, 409},
	}, identity.ForUser(handler.Update))
	huma.Register(group, huma.Operation{
		OperationID: "deleteActivity", Method: http.MethodDelete, Path: "/activities/{id}",
		Summary: "Delete your activity", Tags: []string{"Activities"}, DefaultStatus: http.StatusNoContent,
		Errors: []int{401, 403, 404, 409},
	}, identity.ForUser(handler.Delete))

	huma.Register(group, huma.Operation{
		OperationID: "rebuildActivity", Method: http.MethodPost, Path: "/activities/{id}/rebuild",
		Summary: "Rebuild activity analysis", Tags: []string{"Activities"}, DefaultStatus: http.StatusAccepted,
		Errors: []int{401, 403, 404},
	}, identity.ForUser(handler.Rebuild))
	huma.Register(group, huma.Operation{
		OperationID: "reprocessActivity", Method: http.MethodPost, Path: "/activities/{id}/reprocess",
		Summary: "Reprocess your retained original", Tags: []string{"Activities"}, DefaultStatus: http.StatusAccepted,
		Errors: []int{401, 403, 404},
	}, identity.ForUser(handler.Reprocess))
}
