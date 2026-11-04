package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/auth"
)

func RegisterMaps(contract huma.API, service handlers.MapService, authentication *auth.Service) {
	handler := handlers.NewMaps(service)
	access := identity.NewMiddleware(contract, authentication)
	group := huma.NewGroup(contract)
	group.UseMiddleware(access.Authenticate, access.AuthorizeUser)
	group.UseSimpleModifier(identity.Secure)
	huma.Register(group, huma.Operation{
		OperationID: "rebuildMaps", Method: http.MethodPost, Path: "/maps/rebuild",
		Summary: "Rebuild your saved activity maps", Tags: []string{"Maps"},
		DefaultStatus: http.StatusAccepted, Errors: []int{401, 403},
	}, identity.ForUser(handler.Rebuild))
	huma.Register(group, huma.Operation{
		OperationID: "getHeatmap", Method: http.MethodGet,
		Path: "/maps/heatmap", Summary: "Read your heatmap coverage", Tags: []string{"Maps"},
		Errors: []int{400, 401, 403},
	}, identity.ForUser(handler.Metadata))
	huma.Register(group, huma.Operation{
		OperationID: "getHeatmapTile", Method: http.MethodGet,
		Path: "/maps/heatmap/tiles/{z}/{x}/{y}", Summary: "Read a private heatmap tile", Tags: []string{"Maps"},
		Responses: pngResponses(),
		Errors:    []int{400, 401, 403},
	}, identity.ForUser(handler.Tile))
	huma.Register(group, huma.Operation{
		OperationID: "getActivityMapImage", Method: http.MethodGet,
		Path: "/activities/{id}/map.png", Summary: "Read the saved activity map preview", Tags: []string{"Maps"},
		Responses: pngResponses(),
		Errors:    []int{400, 401, 403, 404},
	}, identity.ForUser(handler.Image))
}

func pngResponses() map[string]*huma.Response {
	return map[string]*huma.Response{"200": {Description: "PNG image", Content: map[string]*huma.MediaType{
		"image/png": {Schema: &huma.Schema{Type: "string", Format: "binary"}},
	}}}
}
