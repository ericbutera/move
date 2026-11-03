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
	group.UseMiddleware(access.Authenticate, access.AuthorizeUser)
	group.UseSimpleModifier(identity.Secure)
	huma.Register(group, huma.Operation{
		OperationID: "listActivities", Method: http.MethodGet, Path: "/activities",
		Summary: "List your activities", Tags: []string{"Activities"}, Errors: []int{400, 401, 403},
	}, identity.ForUser(handler.List))
	huma.Register(group, huma.Operation{
		OperationID: "getActivity", Method: http.MethodGet, Path: "/activities/{id}",
		Summary: "Read an activity", Tags: []string{"Activities"}, Errors: []int{401, 403, 404},
	}, identity.ForUser(handler.Detail))
	huma.Register(group, huma.Operation{
		OperationID: "getActivityRoute", Method: http.MethodGet, Path: "/activities/{id}/route",
		Summary: "Read an activity route", Tags: []string{"Activities"}, Errors: []int{401, 403, 404},
	}, identity.ForUser(handler.Route))

	huma.Register(group, huma.Operation{
		OperationID: "updateActivity", Method: http.MethodPatch, Path: "/activities/{id}",
		Summary: "Edit your activity", Tags: []string{"Activities"}, Errors: []int{400, 401, 403, 404},
	}, identity.ForUser(handler.Update))
	huma.Register(group, huma.Operation{
		OperationID: "deleteActivity", Method: http.MethodDelete, Path: "/activities/{id}",
		Summary: "Delete your activity", Tags: []string{"Activities"}, DefaultStatus: http.StatusNoContent,
		Errors: []int{401, 403, 404},
	}, identity.ForUser(handler.Delete))

	huma.Register(group, huma.Operation{
		OperationID: "getActivityAnalysis", Method: http.MethodGet, Path: "/activities/{id}/analysis",
		Summary: "Read activity detail cards", Tags: []string{"Activities"}, Errors: []int{400, 401, 403, 404},
	}, identity.ForUser(handler.Analysis))
}
