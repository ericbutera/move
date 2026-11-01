package models

import (
	"time"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

type SubmitImportRequest struct {
	Body struct {
		ActivityFileID uuid.UUID `json:"activity_file_id" format:"uuid" doc:"Retained activity file to process."`
	}
}
type ImportCommand struct {
	ID             uuid.UUID `json:"id"               format:"uuid" doc:"Processing attempt."`
	UserID         uuid.UUID `json:"user_id"          format:"uuid"`
	ActivityFileID uuid.UUID `json:"activity_file_id" format:"uuid"`
}
type ImportResult struct {
	Status     string      `json:"status"                example:"ignored"                   doc:"Activity import result."`
	ActivityID *uuid.UUID  `json:"activity_id,omitempty" format:"uuid"`
	Duplicates []Duplicate `json:"duplicates"            doc:"Existing matching activities." example:"[]"`
}
type Duplicate struct {
	Activity

	Reason string `json:"reason" example:"This exact activity has already been imported."`
}
type ImportAcceptedResponse struct {
	CacheControl string `header:"Cache-Control" example:"no-store"`
	Body         ImportCommand
}

type ActivityImport struct {
	ImportResult

	ID             uuid.UUID `json:"id"               format:"uuid"`
	ActivityFileID uuid.UUID `json:"activity_file_id" format:"uuid"`
	Filename       string    `json:"filename"`
	Error          string    `json:"error"`
	CreatedAt      time.Time `json:"created_at"`
}

type (
	ImportHistoryRequest struct{ PageRequest }
	ImportDetailsRequest struct {
		ImportID uuid.UUID `path:"id" format:"uuid"`
	}
)

type ImportHistoryResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         pagination.Page[ActivityImport]
}
type ImportDetailsResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         ActivityImport
}

// ActivityUploadRequest carries one complete activity.
type ActivityUploadRequest struct {
	Filename string `query:"filename" minLength:"1" maxLength:"255" example:"ride.gpx" doc:"FIT, TCX or GPX filename."`

	RawBody []byte `contentType:"application/octet-stream" required:"true"`
}

func NewImportCommand(command activities.Command) ImportCommand {
	return ImportCommand{ID: command.ID, UserID: command.UserID, ActivityFileID: command.ActivityFileID}
}

func NewImportResult(result activities.Result) ImportResult {
	return ImportResult{
		Status: result.Status, ActivityID: result.ActivityID, Duplicates: lo.Map(result.Duplicates, newDuplicate),
	}
}

func newDuplicate(row activities.Duplicate, _ int) Duplicate {
	return Duplicate{Activity: NewActivity(row.Activity), Reason: row.Reason}
}

func NewActivityImport(row activities.ActivityImport) ActivityImport {
	result := ActivityImport{
		ImportResult: NewImportResult(row.Result), ID: row.ID,
		ActivityFileID: row.ActivityFileID, Filename: row.Filename, Error: row.Error, CreatedAt: row.CreatedAt,
	}

	return result
}
