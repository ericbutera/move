package models

import "github.com/google/uuid"

type ActivityUploadRequest struct {
	Filename string `query:"filename"                       minLength:"1"   maxLength:"255" example:"ride.gpx"`
	RawBody  []byte `contentType:"application/octet-stream" required:"true"`
}

type ActivityUploadResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         struct {
		ID uuid.UUID `json:"id" format:"uuid" doc:"Queued activity identifier."`
	}
}
