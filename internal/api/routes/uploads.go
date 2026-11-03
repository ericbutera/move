package routes

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/uploads"
)

func RegisterUploads(contract huma.API, service handlers.UploadService, authentication *auth.Service) {
	handler := handlers.NewUploads(service)
	access := identity.NewMiddleware(contract, authentication)
	group := huma.NewGroup(contract)
	group.UseMiddleware(access.Authenticate, access.AuthorizeUser)
	group.UseSimpleModifier(identity.Secure)

	// Accept one RawActivity and enqueue ingestion; no parsing runs in the request.
	huma.Register(group, huma.Operation{
		OperationID: "uploadActivity", Method: http.MethodPost, Path: "/uploads/activities",
		Summary: "Upload and enqueue activity import for a single supported file",
		Tags:    []string{"Uploads"}, DefaultStatus: http.StatusAccepted,
		MaxBodyBytes: uploads.MaxActivityUploadSize, BodyReadTimeout: 30 * time.Second,
		Errors: []int{400, 401, 403, 413},
	}, identity.ForUser(handler.Activity))
	huma.Register(group, huma.Operation{
		OperationID: "listUploads", Method: http.MethodGet, Path: "/uploads/activities",
		Summary: "List your uploaded activity files", Tags: []string{"Uploads"}, Errors: []int{400, 401, 403},
	}, identity.ForUser(handler.History))
}
