package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/auth"
)

func RegisterAdminSegments(contract huma.API, service handlers.AdminSegmentService, authentication *auth.Service) {
	handler := handlers.NewAdminSegments(service)
	access := identity.NewMiddleware(contract, authentication)
	group := huma.NewGroup(contract, "/admin")
	group.UseMiddleware(access.Authenticate, access.AuthorizeUser, access.AuthorizeAdmin)
	group.UseSimpleModifier(identity.Secure)
	huma.Register(group, huma.Operation{
		OperationID: "regenerateAdminSegments", Method: http.MethodPost, Path: "/users/{id}/segments/regenerate",
		Summary: "Regenerate efforts for selected segments", Tags: []string{"Admin"}, DefaultStatus: http.StatusAccepted,
		Errors: []int{400, 401, 403, 404, 409, 503},
	}, identity.ForUser(handler.Regenerate))

	huma.Register(group, huma.Operation{OperationID: "exportAdminSegments", Method: http.MethodGet, Path: "/users/{id}/segments/export", Summary: "Export a page of segment definitions", Tags: []string{"Admin"}, Errors: []int{400, 401, 403, 404, 503}}, identity.ForUser(handler.Export))
	huma.Register(group, huma.Operation{OperationID: "importAdminSegment", Method: http.MethodPost, Path: "/users/{id}/segments/import", Summary: "Import a segment definition", Tags: []string{"Admin"}, MaxBodyBytes: 8 * 1024 * 1024, Errors: []int{400, 401, 403, 404, 413, 503}}, identity.ForUser(handler.Import))
}
