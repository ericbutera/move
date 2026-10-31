package models

import (
	"time"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/google/uuid"
)

type Upload struct {
	ImportResult

	ID        uuid.UUID `json:"id"         format:"uuid"`
	FileID    uuid.UUID `json:"file_id"    format:"uuid"`
	Filename  string    `json:"filename"`
	Error     string    `json:"error"`
	CreatedAt time.Time `json:"created_at"`
}

type (
	UploadHistoryRequest struct{ PageRequest }
	UploadDetailsRequest struct {
		UploadID uuid.UUID `path:"id" format:"uuid"`
	}
)

type UploadHistoryResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         pagination.Page[Upload]
}
type UploadDetailsResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         Upload
}

func NewUpload(row activities.ActivityImport) Upload {
	return Upload{
		ImportResult: NewImportResult(row.Result), ID: row.ID, FileID: row.FileID,
		Filename: row.Filename, Error: row.Error, CreatedAt: row.CreatedAt,
	}
}

// ActivityUploadRequest carries one complete activity.
type ActivityUploadRequest struct {
	Filename string `query:"filename" minLength:"1" maxLength:"255" example:"ride.gpx" doc:"FIT, TCX or GPX filename."`

	RawBody []byte `contentType:"application/octet-stream" required:"true"`
}
