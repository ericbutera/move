package routes

import (
	"net/http"
	"strconv"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/activities/files"
	"github.com/ericbutera/move/internal/api/handlers"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/auth"
	"github.com/labstack/echo/v5"
)

func RegisterUploads(
	server *echo.Echo, contract huma.API, service handlers.UploadService,
	authentication *auth.Service,
) {
	handler := handlers.NewUploads(service, contract)
	access := identity.NewMiddleware(contract, authentication)
	group := huma.NewGroup(contract)
	group.UseMiddleware(access.Authenticate, access.AuthorizeOwner, handler.RequireAvailable)
	group.UseSimpleModifier(identity.Secure)

	errors := []int{
		http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
		http.StatusNotFound, http.StatusServiceUnavailable, http.StatusNotAcceptable,
	}
	huma.Register(group, huma.Operation{
		OperationID: "submitImport", Method: http.MethodPost, Path: "/uploads/{id}/import",
		Summary: "Retry an import or approve duplicate publication",
		Tags:    []string{"Imports"}, DefaultStatus: http.StatusAccepted,
		Errors: append(append([]int{}, errors...),
			http.StatusConflict, http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType),
		MaxBodyBytes: 4096,
	}, identity.ForOwner(handler.Submit))
	huma.Register(group, huma.Operation{
		OperationID: "getImportStatus", Method: http.MethodGet, Path: "/uploads/{id}/import",
		Summary: "Read saved import state", Tags: []string{"Imports"}, Errors: errors,
	}, identity.ForOwner(handler.Status))

	native := server.Group("/api", identity.RequireBearer(authentication))
	native.POST("/uploads", identity.ForEchoOwner(authentication, handler.Transfer))
	native.POST("/uploads/", identity.ForEchoOwner(authentication, handler.Transfer))
	native.PATCH("/uploads/:id", identity.ForEchoOwner(authentication, handler.Transfer))
	native.HEAD("/uploads/:id", identity.ForEchoOwner(authentication, handler.Transfer))
	documentUploadRoutes(contract)
}

func documentUploadRoutes(contract huma.API) {
	for _, operation := range []huma.Operation{
		{OperationID: "createUpload", Method: http.MethodPost, Path: "/uploads", DefaultStatus: http.StatusCreated},
		{OperationID: "createUploadWithSlash", Method: http.MethodPost, Path: "/uploads/", DefaultStatus: http.StatusCreated},
		{OperationID: "appendUpload", Method: http.MethodPatch, Path: "/uploads/{id}", DefaultStatus: http.StatusNoContent},
		{OperationID: "getUploadOffset", Method: http.MethodHead, Path: "/uploads/{id}", DefaultStatus: http.StatusOK},
	} {
		operation.Summary = "Transfer a recording using the native tus protocol"
		operation.Description = "The tus library owns transfer validation, streaming, offsets and protocol errors." +
			" Upload creation reserves server-side processing; complete recordings are imported without another browser request."
		operation.Tags = []string{"Uploads"}
		identity.Secure(&operation)
		operation.Parameters = uploadParameters(operation.Method)

		operation.Responses = uploadResponses(operation.DefaultStatus)
		if operation.Method != http.MethodPost {
			operation.Parameters = append(operation.Parameters, &huma.Param{
				Name: "id", In: "path", Required: true,
				Schema: &huma.Schema{Type: "string", Format: "uuid"},
			})
		}

		if operation.Method != http.MethodHead {
			operation.RequestBody = &huma.RequestBody{
				Required: operation.Method == http.MethodPatch,
				Content: map[string]*huma.MediaType{
					"application/offset+octet-stream": {Schema: &huma.Schema{Type: "string", Format: "binary"}},
				},
			}
		}

		contract.OpenAPI().AddOperation(&operation)
	}
}

func uploadParameters(method string) []*huma.Param {
	parameters := []*huma.Param{{
		Name: "Tus-Resumable", In: "header", Required: true,
		Schema: &huma.Schema{Type: "string", Enum: []any{"1.0.0"}},
	}}

	switch method {
	case http.MethodPost:
		parameters = append(parameters,
			&huma.Param{
				Name: "Upload-Length", In: "header", Required: true,
				Schema: &huma.Schema{
					Type: "integer", Minimum: new(float64(0)),
					Maximum: new(float64(files.MaxActivitySize)),
				},
			},
			&huma.Param{
				Name: "Upload-Metadata", In: "header",
				Description: "Comma-separated tus metadata; filename is base64 encoded.", Schema: &huma.Schema{Type: "string"},
			})
	case http.MethodPatch:
		parameters = append(parameters, &huma.Param{
			Name: "Upload-Offset", In: "header", Required: true,
			Schema: &huma.Schema{Type: "integer", Minimum: new(float64(0))},
		})
	}

	return parameters
}

func uploadResponses(success int) map[string]*huma.Response {
	headers := map[string]*huma.Param{}
	for _, name := range []string{"Location", "Tus-Resumable", "Upload-Offset", "Upload-Length", "Cache-Control"} {
		headers[name] = &huma.Param{Schema: &huma.Schema{Type: "string"}}
	}

	responses := map[string]*huma.Response{
		strconv.Itoa(success): {Description: http.StatusText(success), Headers: headers},
	}
	for _, status := range []int{400, 401, 403, 404, 409, 412, 413, 415, 423, 500, 503} {
		responses[strconv.Itoa(status)] = &huma.Response{
			Description: http.StatusText(status),
			Content: map[string]*huma.MediaType{
				"application/problem+json": {Schema: &huma.Schema{Ref: "#/components/schemas/ErrorModel"}},
				"text/plain":               {Schema: &huma.Schema{Type: "string"}},
			},
		}
	}

	return responses
}
