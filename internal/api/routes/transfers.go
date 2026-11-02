package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/labstack/echo/v5"
)

// RegisterTransfers keeps protocol bytes on Echo's native streaming path. The
// standard bearer/user middleware still guards every chunk and status request.
func RegisterTransfers(server *echo.Echo, contract huma.API, service handlers.ArchiveTransfers,
	authentication *auth.Service,
) {
	documentTransfers(contract)

	handler := handlers.NewTransfers(service)
	base := "/api" + uploads.ArchiveUploadPath

	stream := identity.ForEchoUser(authentication, handler.Stream)
	for _, path := range []string{base, base + "/", base + "/:id"} {
		server.Any(path, stream, identity.RequireBearer(authentication))
	}

	access := identity.NewMiddleware(contract, authentication)
	group := huma.NewGroup(contract)
	group.UseMiddleware(access.Authenticate, access.AuthorizeUser)
	group.UseSimpleModifier(identity.Secure)
	huma.Register(group, huma.Operation{
		OperationID: "completeArchiveUpload", Method: http.MethodPost, Path: uploads.ArchiveUploadPath + "/{id}/complete",
		Summary: "Start importing your completed ZIP upload", Tags: []string{"Uploads"},
		DefaultStatus: http.StatusAccepted, Errors: []int{400, 401, 403, 404, 409},
	}, identity.ForUser(handler.Complete))
}

// tus-js-client implements these protocol calls; OpenAPI describes them without
// a Huma input/body decoder that would buffer PATCH bytes before tusd reads them.
func documentTransfers(contract huma.API) {
	for _, method := range []string{http.MethodPost, http.MethodHead, http.MethodPatch, http.MethodDelete} {
		path := uploads.ArchiveUploadPath + "/{id}"
		if method == http.MethodPost {
			path = uploads.ArchiveUploadPath
		}

		operation := &huma.Operation{
			Method: method, Path: path, Tags: []string{"Uploads"},
			Summary:   "Resumable ZIP transfer using the tus protocol",
			Responses: map[string]*huma.Response{"default": {Description: "tus protocol response"}},
		}
		if method != http.MethodPost {
			operation.Parameters = []*huma.Param{{Name: "id", In: "path", Required: true, Schema: &huma.Schema{Type: "string"}}}
		}

		identity.Secure(operation)
		contract.OpenAPI().AddOperation(operation)
	}
}
