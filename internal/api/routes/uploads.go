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
	registerUploadHistory(group, handler)

	errors := []int{
		http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
		http.StatusNotFound, http.StatusServiceUnavailable, http.StatusNotAcceptable,
	}
	huma.Register(group, huma.Operation{
		OperationID: "submitImport", Method: http.MethodPost, Path: "/activity-imports",
		Summary: "Start a new import attempt from a retained original",
		Tags:    []string{"Imports"}, DefaultStatus: http.StatusAccepted,
		Errors: append(append([]int{}, errors...),
			http.StatusConflict, http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType),
		MaxBodyBytes: 4096,
	}, identity.ForUser(handler.Submit))
	huma.Register(group, huma.Operation{
		OperationID: "getImportStatus", Method: http.MethodGet, Path: "/activity-imports/{id}",
		Summary: "Read saved import state", Tags: []string{"Imports"}, Errors: errors,
	}, identity.ForUser(handler.Status))

	huma.Register(group, huma.Operation{
		OperationID: "uploadActivity", Method: http.MethodPost, Path: "/uploads/activities",
		Summary: "Upload one complete FIT, TCX or GPX activity smaller than 50 MB",
		Tags:    []string{"Uploads"}, DefaultStatus: http.StatusAccepted,
		MaxBodyBytes: uploads.MaxActivityUploadSize, BodyReadTimeout: 30 * time.Second,
		Errors: append(append([]int{}, errors...), http.StatusRequestEntityTooLarge),
	}, identity.ForUser(handler.Activity))
}
