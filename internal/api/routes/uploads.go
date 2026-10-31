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

func RegisterUploads(
	contract huma.API, service handlers.UploadService,
	authentication *auth.Service,
) {
	handler := handlers.NewUploads(service, contract)
	access := identity.NewMiddleware(contract, authentication)
	group := huma.NewGroup(contract)
	group.UseMiddleware(access.Authenticate, access.AuthorizeUser, handler.RequireAvailable)
	group.UseSimpleModifier(identity.Secure)

	// History reads saved attempts for the signed-in user without starting or repairing processing.
	huma.Register(group, huma.Operation{
		OperationID: "listImports", Method: http.MethodGet, Path: "/activities/import",
		Summary: "Read private import history", Tags: []string{"Imports"}, Errors: []int{400, 401, 403, 503},
	}, identity.ForUser(handler.History))

	// Detail reads the saved outcome, consulting workflow status only for pending or legacy attempts.
	huma.Register(group, huma.Operation{
		OperationID: "getImport", Method: http.MethodGet, Path: "/activities/imports/{id}",
		Summary: "Read import progress, result and errors", Tags: []string{"Imports"}, Errors: []int{400, 401, 403, 404, 503},
	}, identity.ForUser(handler.Details))

	errors := []int{
		http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
		http.StatusNotFound, http.StatusServiceUnavailable, http.StatusNotAcceptable,
	}

	// An explicit retry creates a new attempt using the user's retained original.
	huma.Register(group, huma.Operation{
		OperationID: "submitImport", Method: http.MethodPost, Path: "/activities/import",
		Summary: "Start a new import attempt from a retained original",
		Tags:    []string{"Imports"}, DefaultStatus: http.StatusAccepted,
		Errors: append(append([]int{}, errors...),
			http.StatusConflict, http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType),
		MaxBodyBytes: 4096,
	}, identity.ForUser(handler.Submit))

	// A complete single-file upload retains the original and starts processing; transfers cannot resume.
	huma.Register(group, huma.Operation{
		OperationID: "uploadActivity", Method: http.MethodPost, Path: "/uploads/activities",
		Summary: "Upload one complete FIT, TCX or GPX activity smaller than 50 MB",
		Tags:    []string{"Uploads"}, DefaultStatus: http.StatusAccepted,
		MaxBodyBytes: uploads.MaxActivityUploadSize, BodyReadTimeout: 30 * time.Second,
		Errors: append(append([]int{}, errors...), http.StatusRequestEntityTooLarge),
	}, identity.ForUser(handler.Activity))
}
