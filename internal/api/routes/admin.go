package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/auth"
)

func RegisterAdmin(contract huma.API, service handlers.AdminService, authentication *auth.Service) {
	handler := handlers.NewAdmin(service)
	access := identity.NewMiddleware(contract, authentication)
	group := huma.NewGroup(contract, "/admin")
	group.UseMiddleware(access.Authenticate, access.AuthorizeUser, access.AuthorizeAdmin)
	group.UseSimpleModifier(identity.Secure)
	registerAdminUsers(group, handler)
	registerAdminActivities(group, handler)
	registerAdminIntegrations(group, handler)
}

func registerAdminUsers(group huma.API, handler *handlers.Admin) {
	huma.Register(group, huma.Operation{
		OperationID: "listAdminUsers", Method: http.MethodGet, Path: "/users",
		Summary: "List users", Tags: []string{"Admin"}, Errors: []int{400, 401, 403, 404, 409, 503},
	}, identity.ForUser(handler.Users))
	huma.Register(group, huma.Operation{
		OperationID: "getAdminUser", Method: http.MethodGet, Path: "/users/{id}",
		Summary: "Read a user", Tags: []string{"Admin"}, Errors: []int{400, 401, 403, 404, 409, 503},
	}, identity.ForUser(handler.User))
	huma.Register(group, huma.Operation{
		OperationID: "updateAdminUser", Method: http.MethodPatch, Path: "/users/{id}",
		Summary: "Update user access", Tags: []string{"Admin"}, Errors: []int{400, 401, 403, 404, 409, 503},
	}, identity.ForUser(handler.UpdateUser))
}

func registerAdminActivities(group huma.API, handler *handlers.Admin) {
	huma.Register(group, huma.Operation{
		OperationID: "listAdminActivities", Method: http.MethodGet, Path: "/activities",
		Summary: "List all activities", Tags: []string{"Admin"}, Errors: []int{400, 401, 403, 404, 409, 503},
	}, identity.ForUser(handler.Activities))
	huma.Register(group, huma.Operation{
		OperationID: "getAdminActivity", Method: http.MethodGet, Path: "/activities/{id}",
		Summary: "Read an activity", Tags: []string{"Admin"}, Errors: []int{400, 401, 403, 404, 409, 503},
	}, identity.ForUser(handler.Activity))
	huma.Register(group, huma.Operation{
		OperationID: "reprocessAdminActivity", Method: http.MethodPost, Path: "/activities/{id}/reprocess",
		Summary: "Reprocess a retained original", Tags: []string{"Admin"}, Errors: []int{400, 401, 403, 404, 409, 503}, DefaultStatus: http.StatusAccepted,
	}, identity.ForUser(handler.ReprocessActivity))
	huma.Register(group, huma.Operation{
		OperationID: "rebuildAdminActivity", Method: http.MethodPost, Path: "/activities/{id}/rebuild",
		Summary: "Rebuild activity analysis", Tags: []string{"Admin"}, Errors: []int{400, 401, 403, 404, 409, 503}, DefaultStatus: http.StatusAccepted,
	}, identity.ForUser(handler.RebuildActivity))
	huma.Register(group, huma.Operation{
		OperationID: "deleteAdminActivity", Method: http.MethodDelete, Path: "/activities/{id}",
		Summary: "Delete an activity", Tags: []string{"Admin"}, Errors: []int{400, 401, 403, 404, 409, 503}, DefaultStatus: http.StatusNoContent,
	}, identity.ForUser(handler.DeleteActivity))
}

func registerAdminIntegrations(group huma.API, handler *handlers.Admin) {
	huma.Register(group, huma.Operation{
		OperationID: "getAdminReceiptExecution", Method: http.MethodGet, Path: "/integrations/receipts/{id}",
		Summary: "Read integration import status", Tags: []string{"Admin"}, Errors: []int{400, 401, 403, 404, 409, 503},
	}, identity.ForUser(handler.ReceiptExecution))
	huma.Register(group, huma.Operation{
		OperationID: "rerunAdminReceipt", Method: http.MethodPost, Path: "/integrations/receipts/{id}/rerun",
		Summary: "Rerun a failed integration import", Tags: []string{"Admin"}, Errors: []int{400, 401, 403, 404, 409, 503}, DefaultStatus: http.StatusAccepted,
	}, identity.ForUser(handler.RerunReceipt))
	huma.Register(group, huma.Operation{
		OperationID: "listAdminFlags", Method: http.MethodGet, Path: "/feature-flags",
		Summary: "List feature flags", Tags: []string{"Admin"}, Errors: []int{400, 401, 403, 404, 409, 503},
	}, identity.ForUser(handler.Flags))
	huma.Register(group, huma.Operation{
		OperationID: "updateAdminFlag", Method: http.MethodPatch, Path: "/feature-flags/{key}",
		Summary: "Update an existing feature flag", Tags: []string{"Admin"}, Errors: []int{400, 401, 403, 404, 409, 503},
	}, identity.ForUser(handler.UpdateFlag))
	huma.Register(group, huma.Operation{
		OperationID: "listAdminStravaConnections", Method: http.MethodGet, Path: "/integrations/strava/users",
		Summary: "List connected Strava users", Tags: []string{"Admin"}, Errors: []int{400, 401, 403, 404, 409, 503},
	}, identity.ForUser(handler.Connections))
	huma.Register(group, huma.Operation{
		OperationID: "disconnectAdminStrava", Method: http.MethodDelete, Path: "/integrations/strava/users/{id}",
		Summary: "Disconnect a user's Strava account", Tags: []string{"Admin"}, Errors: []int{400, 401, 403, 404, 409, 503}, DefaultStatus: http.StatusNoContent,
	}, identity.ForUser(handler.DisconnectStrava))
	huma.Register(group, huma.Operation{
		OperationID: "listAdminReceipts", Method: http.MethodGet, Path: "/integrations/receipts",
		Summary: "List Strava delivery receipts", Tags: []string{"Admin"}, Errors: []int{400, 401, 403, 404, 409, 503},
	}, identity.ForUser(handler.Receipts))
}
