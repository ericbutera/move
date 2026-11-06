package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
)

func registerSegmentBuilder(group huma.API, handler *handlers.Segments) {
	huma.Register(group, huma.Operation{
		OperationID: "getSegmentBuilderSource",
		Method:      http.MethodGet, Path: "/activities/{id}/segment-source",
		Summary: "Read a continuous activity route for segment creation", Tags: []string{"Segments"},
		Errors: []int{400, 401, 403, 404},
	}, identity.ForUser(handler.Builder))
	huma.Register(group, huma.Operation{
		OperationID: "createSegmentFromActivity",
		Method:      http.MethodPost, Path: "/activities/{id}/segments",
		Summary: "Create a segment from a saved activity route", Tags: []string{"Segments"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{400, 401, 403, 404, 409},
	}, identity.ForUser(handler.CreateFromActivity))
}
