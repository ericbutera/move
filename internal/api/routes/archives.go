package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/storage/bucket"
)

func RegisterArchives(contract huma.API, service handlers.ArchiveService, authentication *auth.Service) {
	handler := handlers.NewArchives(service)
	access := identity.NewMiddleware(contract, authentication)
	group := huma.NewGroup(contract)
	group.UseMiddleware(access.Authenticate, access.AuthorizeUser)
	group.UseSimpleModifier(identity.Secure)
	huma.Register(group, huma.Operation{
		OperationID: "uploadArchive", Method: http.MethodPost, Path: "/uploads/archives",
		Summary: "Import a Garmin or Strava activity-history ZIP", Tags: []string{"Uploads"},
		DefaultStatus: http.StatusAccepted, MaxBodyBytes: bucket.MaxArchiveBytes,
		RequestBody: &huma.RequestBody{Required: true, Content: map[string]*huma.MediaType{
			"application/octet-stream": {Schema: &huma.Schema{Type: "string", Format: "binary"}},
		}}, Errors: []int{400, 401, 403, 413},
	}, identity.ForUser(handler.Upload))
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
