// Package bulk defines browser contracts for private bulk-import history.
package bulk

import (
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/bulk"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/google/uuid"
)

type Request struct {
	ID uuid.UUID `path:"id" format:"uuid"`
}
type (
	HistoryRequest struct{ models.PageRequest }
	ItemsRequest   struct {
		Request
		models.PageRequest
	}
)

type Progress struct {
	ID          uuid.UUID `json:"id"          format:"uuid"`
	Filename    string    `json:"filename"`
	Provider    string    `json:"provider"    enum:"garmin,strava"`
	Status      string    `json:"status"`
	AttemptID   string    `json:"attempt_id"`
	Error       string    `json:"error"`
	Inventoried bool      `json:"inventoried"`
	Total       int       `json:"total"`
	Processed   int       `json:"processed"`
	Imported    int       `json:"imported"`
	Duplicates  int       `json:"duplicates"`
	Failed      int       `json:"failed"`
	CreatedAt   time.Time `json:"created_at"`
}
type Item struct {
	ID       uuid.UUID            `json:"id"               format:"uuid"`
	Sequence int                  `json:"sequence"`
	Filename string               `json:"filename"`
	Status   string               `json:"status"`
	Error    string               `json:"error"`
	Result   *models.ImportResult `json:"result,omitempty"`
}
type ProgressResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         Progress
}
type HistoryResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         pagination.Page[Progress]
}
type ItemsResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         pagination.Page[Item]
}

func NewProgress(input bulk.Progress) Progress {
	return Progress{
		ID: input.Job.ID, Filename: input.Job.Filename, Provider: string(input.Job.Provider), Status: input.Job.Status,
		AttemptID: input.Job.AttemptID,
		Error:     input.Job.Error, Inventoried: input.Job.Inventoried, Total: input.Total, Processed: input.Processed,
		Imported: input.Imported, Duplicates: input.Duplicates, Failed: input.Failed, CreatedAt: input.Job.CreatedAt,
	}
}

func NewItem(input bulk.Item) Item {
	result := Item{
		ID: input.ID, Sequence: input.Sequence, Filename: input.Entry.Name, Status: input.Status, Error: input.Error,
	}
	if input.Result != nil {
		value := models.NewImportResult(*input.Result)
		result.Result = &value
	}

	return result
}

type Accepted struct {
	ID        uuid.UUID `json:"id"         format:"uuid"`
	AttemptID string    `json:"attempt_id"`
}
type AcceptedResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         Accepted
}
