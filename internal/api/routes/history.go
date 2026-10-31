package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
)

func registerUploadHistory(group huma.API, handler *handlers.Uploads) {
	huma.Register(group, huma.Operation{
		OperationID: "listUploads", Method: http.MethodGet, Path: "/uploads",
		Summary: "Read saved upload history", Tags: []string{"Uploads"}, Errors: []int{400, 401, 403, 503},
	}, identity.ForUser(handler.History))
	huma.Register(group, huma.Operation{
		OperationID: "getUploadDetails", Method: http.MethodGet, Path: "/uploads/{id}",
		Summary: "Read saved upload results and errors", Tags: []string{"Uploads"}, Errors: []int{400, 401, 403, 404, 503},
	}, identity.ForUser(handler.Details))
}
