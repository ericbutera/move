package models

import (
	"time"

	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/google/uuid"
)

// ActivityUploadRequest carries one uploaded file and its client filename.
type ActivityUploadRequest struct {
	Filename string `query:"filename"                       minLength:"1"   maxLength:"255" example:"ride.gpx"`
	RawBody  []byte `contentType:"application/octet-stream" required:"true"`
}

// UploadListRequest is the history request used by handlers, services and repositories.
type UploadListRequest struct {
	Cursor string `query:"cursor" maxLength:"512"`
	Limit  int    `query:"limit"  default:"25"    minimum:"1" maximum:"100"`

	after *UploadPosition
}

// UploadPosition contains only the indexed receipt position.
type UploadPosition struct {
	CreatedAt time.Time `json:"created_at"`
	ID        uuid.UUID `json:"id"`
}

func (request UploadListRequest) Prepare() (UploadListRequest, error) {
	request.Limit = pagination.Limit(request.Limit, 25)
	request.after = nil

	if request.Cursor == "" {
		return request, nil
	}

	var position UploadPosition
	if err := pagination.DecodeCursor(request.Cursor, &position); err != nil {
		return request, err
	}

	if position.ID == uuid.Nil || position.CreatedAt.IsZero() {
		return request, pagination.ErrInvalidCursor
	}

	request.after = &position

	return request, nil
}

func (request UploadListRequest) FetchLimit() int        { return request.Limit + 1 }
func (request UploadListRequest) After() *UploadPosition { return request.after }
