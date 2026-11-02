package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/auth"
)

func RegisterArchives(contract huma.API, service handlers.ArchiveService, authentication *auth.Service) {
	handler := handlers.NewArchives(service)
	access := identity.NewMiddleware(contract, authentication)
	group := huma.NewGroup(contract)
	group.UseMiddleware(access.Authenticate, access.AuthorizeUser)
	group.UseSimpleModifier(identity.Secure)
	huma.Register(group, huma.Operation{
		OperationID: "getArchiveImport", Method: http.MethodGet, Path: "/uploads/archives/{id}",
		Summary: "Read the status of your history import", Tags: []string{"Uploads"}, Errors: []int{401, 403, 404},
	}, identity.ForUser(handler.Status))
	huma.Register(group, huma.Operation{
		OperationID: "retryArchiveImport", Method: http.MethodPost, Path: "/uploads/archives/{id}/retry",
		Summary: "Reprocess your retained history ZIP", Tags: []string{"Uploads"},
		DefaultStatus: http.StatusAccepted, Errors: []int{401, 403, 404},
	}, identity.ForUser(handler.Retry))
}
