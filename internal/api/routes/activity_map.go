package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
)

func registerActivityMap(group huma.API, handler *handlers.Activities) {
	huma.Register(group, huma.Operation{
		OperationID: "getActivityMap", Method: http.MethodGet, Path: "/activities/{id}/map",
		Summary: "Read an activity map and its overlays", Tags: []string{"Activities"}, Errors: []int{401, 403, 404},
	}, identity.ForUser(handler.Map))
}
