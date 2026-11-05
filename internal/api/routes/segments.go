package routes

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/segment"
)

func RegisterSegments(contract huma.API, service handlers.SegmentService, authentication *auth.Service) {
	handler := handlers.NewSegments(service)
	access := identity.NewMiddleware(contract, authentication)
	group := huma.NewGroup(contract)
	group.UseMiddleware(access.Authenticate, access.AuthorizeUser)
	group.UseSimpleModifier(identity.Secure)
	registerSegmentBuilder(group, handler)
	huma.Register(group, huma.Operation{
		OperationID: "uploadSegment", Method: http.MethodPost, Path: "/segments",
		Summary: "Upload a GPX or TCX segment route", Tags: []string{"Segments"}, DefaultStatus: http.StatusCreated,
		MaxBodyBytes: segment.MaxFileBytes, BodyReadTimeout: 30 * time.Second, Errors: []int{400, 401, 403, 413},
	}, identity.ForUser(handler.Upload))
	huma.Register(group, huma.Operation{
		OperationID: "listSegments", Method: http.MethodGet, Path: "/segments",
		Summary: "List your segments", Tags: []string{"Segments"}, Errors: []int{400, 401, 403},
	}, identity.ForUser(handler.List))
	huma.Register(group, huma.Operation{
		OperationID: "getSegment", Method: http.MethodGet, Path: "/segments/{id}",
		Summary: "Read your segment", Tags: []string{"Segments"}, Errors: []int{401, 403, 404},
	}, identity.ForUser(handler.Get))
	huma.Register(group, huma.Operation{
		OperationID: "updateSegment", Method: http.MethodPatch, Path: "/segments/{id}",
		Summary: "Edit your segment", Tags: []string{"Segments"}, Errors: []int{400, 401, 403, 404},
	}, identity.ForUser(handler.Update))
	huma.Register(group, huma.Operation{
		OperationID: "rebuildSegment", Method: http.MethodPost, Path: "/segments/{id}/rebuild",
		Summary: "Match your segment against activity history again", Tags: []string{"Segments"},
		DefaultStatus: http.StatusAccepted, Errors: []int{401, 403, 404},
	}, identity.ForUser(handler.Rebuild))

	huma.Register(group, huma.Operation{
		OperationID: "deleteSegment", Method: http.MethodDelete, Path: "/segments/{id}",
		Summary: "Delete your segment", Tags: []string{"Segments"}, DefaultStatus: http.StatusNoContent,
		Errors: []int{401, 403, 404, 409},
	}, identity.ForUser(handler.Delete))
}
