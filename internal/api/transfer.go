package api

import (
	"net/http"
	"strconv"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/bulk/archive"
)

func documentBulkTransfer(contract huma.API) {
	for _, operation := range []huma.Operation{
		{
			OperationID: "createBulkTransfer", Method: http.MethodPost,
			Path: "/bulk-imports", DefaultStatus: http.StatusCreated,
		},
		{
			OperationID: "createBulkTransferWithSlash", Method: http.MethodPost,
			Path: "/bulk-imports/", DefaultStatus: http.StatusCreated,
		},
		{
			OperationID: "appendBulkTransfer", Method: http.MethodPatch,
			Path: "/bulk-imports/{id}", DefaultStatus: http.StatusNoContent,
		},
		{
			OperationID: "getBulkTransferOffset", Method: http.MethodHead,
			Path: "/bulk-imports/{id}", DefaultStatus: http.StatusOK,
		},
	} {
		operation.Summary = "Transfer a provider archive using resumable tus"
		operation.Description = "Tus metadata must include provider (garmin or strava) and filename, base64 encoded." +
			" Archives are limited to 2 GiB. After transfer, start processing with runBulkImport."
		operation.Tags = []string{"Bulk imports"}
		secureOperation(&operation)

		operation.Parameters = transferParameters(
			operation.Method, archive.MaxUploadSize, "Base64-encoded filename and provider (garmin or strava).",
		)
		if operation.Method == http.MethodPatch {
			operation.RequestBody = &huma.RequestBody{Required: true, Content: map[string]*huma.MediaType{
				"application/offset+octet-stream": {Schema: &huma.Schema{Type: "string", Format: "binary"}},
			}}
		}

		if operation.Method != http.MethodPost {
			operation.Parameters = append(operation.Parameters, &huma.Param{
				Name: "id", In: "path", Required: true, Schema: &huma.Schema{Type: "string", Format: "uuid"},
			})
		}

		operation.Responses = transferResponses(operation.DefaultStatus)
		contract.OpenAPI().AddOperation(&operation)
	}
}

func transferParameters(method string, limit int64, metadata string) []*huma.Param {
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
					Maximum: new(float64(limit)),
				},
			},
			&huma.Param{
				Name: "Upload-Metadata", In: "header",
				Description: metadata, Schema: &huma.Schema{Type: "string"},
			})
	case http.MethodPatch:
		parameters = append(parameters, &huma.Param{
			Name: "Upload-Offset", In: "header", Required: true,
			Schema: &huma.Schema{Type: "integer", Minimum: new(float64(0))},
		})
	}

	return parameters
}

func transferResponses(success int) map[string]*huma.Response {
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
