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

	// Accept one complete file and enqueue manual intake; no parsing runs in the request.
	huma.Register(group, huma.Operation{
		OperationID: "uploadActivity", Method: http.MethodPost, Path: "/uploads/activities",
		Summary: "Upload one FIT, TCX or GPX original and queue activity creation",
		Tags:    []string{"Uploads"}, DefaultStatus: http.StatusAccepted,
		MaxBodyBytes: uploads.MaxActivityUploadSize, BodyReadTimeout: 30 * time.Second,
		Errors: []int{400, 401, 403, 413},
	}, identity.ForUser(handler.Activity))
}
