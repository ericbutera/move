package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/auth"
)

func RegisterUserReprocess(contract huma.API, service handlers.UserReprocessService, authentication *auth.Service) {
	handler := handlers.NewUserReprocess(service)
	access := identity.NewMiddleware(contract, authentication)
	group := huma.NewGroup(contract)
	group.UseMiddleware(access.Authenticate, access.AuthorizeUser, access.AuthorizeAdmin)
	group.UseSimpleModifier(identity.Secure)
	huma.Register(group, huma.Operation{
		OperationID: "reprocessUserActivities", Method: http.MethodPost, Path: "/admin/users/{user_id}/activities/reprocess",
		Summary: "Reprocess all retained activities for an account", Tags: []string{"Admin"},
		DefaultStatus: http.StatusAccepted, Errors: []int{400, 401, 403, 404},
	}, identity.ForUser(handler.Start))
	huma.Register(group, huma.Operation{
		OperationID: "getUserActivityReprocessing", Method: http.MethodGet, Path: "/admin/users/{user_id}/activities/reprocess",
		Summary: "Read the account's latest retained reprocessing run", Tags: []string{"Admin"}, Errors: []int{400, 401, 403, 404},
	}, identity.ForUser(handler.Status))
}
