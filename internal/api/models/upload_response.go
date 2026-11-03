package models

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/pagination"
)

// UploadPage is the HTTP upload-history body, separate from durable receipts.
type UploadPage struct {
	Uploads    []activity.Upload `json:"uploads"     nullable:"false"`
	NextCursor *string           `json:"next_cursor"`
}

// ActivityUploadResponse confirms that upload storage and enqueueing succeeded.
type ActivityUploadResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         activity.Upload
}

type UploadListResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         UploadPage
}

func NewUploadPage(request UploadListRequest, rows []activity.Upload) (UploadPage, error) {
	visible, last := pagination.Window(rows, request.Limit)

	result := UploadPage{Uploads: visible}
	if last == nil {
		return result, nil
	}

	next, err := pagination.EncodeCursor(UploadPosition{CreatedAt: last.CreatedAt, ID: last.ID})
	if err != nil {
		return UploadPage{}, err
	}

	result.NextCursor = &next

	return result, nil
}
