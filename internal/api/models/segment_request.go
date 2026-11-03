package models

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

type SegmentUploadRequest struct {
	Filename string `query:"filename"                       minLength:"1"   maxLength:"255" example:"FMR.gpx"`
	RawBody  []byte `contentType:"application/octet-stream" required:"true"`
}

type SegmentRequest struct {
	ID uuid.UUID `path:"id" example:"86bb733e-c946-47c1-a9d2-c70224f8c6dd"`
}

type SegmentPatch struct {
	Title   *string `json:"title,omitempty"   minLength:"1"  maxLength:"255" example:"FMR"`
	Mode    *string `json:"mode,omitempty"    enum:"xc,dh"   example:"xc"`
	Starred *bool   `json:"starred,omitempty" example:"true"`
}

type UpdateSegmentRequest struct {
	ID   uuid.UUID `path:"id" example:"86bb733e-c946-47c1-a9d2-c70224f8c6dd"`
	Body SegmentPatch
}

func (request UpdateSegmentRequest) Prepare() (UpdateSegmentRequest, error) {
	patch := &request.Body
	if patch.Title != nil {
		patch.Title = new(strings.TrimSpace(*patch.Title))
		if *patch.Title == "" || utf8.RuneCountInString(*patch.Title) > 255 {
			return request, segment.ErrInvalidEdit
		}
	}

	if patch.Mode != nil && *patch.Mode != "xc" && *patch.Mode != "dh" {
		return request, segment.ErrInvalidEdit
	}

	if *patch == (SegmentPatch{}) {
		return request, segment.ErrInvalidEdit
	}

	return request, nil
}

// SegmentListRequest filters an owner's saved segments by name, filename and type.
type SegmentListRequest struct {
	Cursor string `query:"cursor" maxLength:"512" example:"" doc:"Omit for the first page."`

	Limit int `query:"limit" default:"25" minimum:"1" maximum:"100" example:"25"`

	Search string `query:"search" maxLength:"100" example:"FMR" doc:"Search names and filenames."`

	Mode string `query:"mode" enum:",xc,dh" example:"xc" doc:"Filter by segment type."`

	after *SegmentPosition
}

type SegmentPosition struct {
	CreatedAt time.Time `json:"created_at"`
	ID        uuid.UUID `json:"id"`
	Filter    string    `json:"filter"`
}

func (request SegmentListRequest) Prepare() (SegmentListRequest, error) {
	request.Limit = pagination.Limit(request.Limit, 25)
	request.Search = strings.TrimSpace(request.Search)

	request.after = nil
	if request.Mode != "" && request.Mode != "xc" && request.Mode != "dh" {
		return request, segment.ErrInvalid
	}

	if request.Cursor == "" {
		return request, nil
	}

	var position SegmentPosition
	if err := pagination.DecodeCursor(request.Cursor, &position); err != nil {
		return request, err
	}

	if position.ID == uuid.Nil || position.CreatedAt.IsZero() || position.Filter != request.FilterHash() {
		return request, pagination.ErrInvalidCursor
	}

	request.after = &position

	return request, nil
}

func (request SegmentListRequest) After() *SegmentPosition { return request.after }
func (request SegmentListRequest) FetchLimit() int         { return request.Limit + 1 }

func (request SegmentListRequest) FilterHash() string {
	digest := sha256.Sum256([]byte(request.Search + "\x00" + request.Mode))

	return hex.EncodeToString(digest[:])
}
