package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/recording"
)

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
		secureOperation(&operation)
		operation.Parameters = transferParameters(
			operation.Method, recording.MaxRecordingSize, "Comma-separated tus metadata; filename is base64 encoded.",
		)

		operation.Responses = transferResponses(operation.DefaultStatus)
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
