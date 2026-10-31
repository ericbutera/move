package models

import (
	"github.com/ericbutera/move/internal/activities"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

type UploadRequest struct {
	UploadID uuid.UUID `path:"id" example:"00000000-0000-4000-8000-000000000003" format:"uuid"`
}

type ImportOptions struct {
	AllowDuplicates bool `json:"allow_duplicates,omitempty" example:"false" doc:"Allow duplicate publication."`
}

type SubmitImportRequest struct {
	UploadRequest

	Body *ImportOptions `required:"false"`
}

func (input SubmitImportRequest) AllowsDuplicates() bool {
	return input.Body != nil && input.Body.AllowDuplicates
}

type ImportStatusRequest struct {
	UploadRequest

	AllowDuplicates bool `query:"allow_duplicates" default:"false" example:"false" doc:"Submitted permission."`
}

type ImportCommand struct {
	ID              uuid.UUID `json:"id"               example:"00000000-0000-4000-8000-000000000001" format:"uuid"`
	OwnerID         uuid.UUID `json:"owner_id"         example:"00000000-0000-4000-8000-000000000002" format:"uuid"`
	SourceID        uuid.UUID `json:"source_id"        example:"00000000-0000-4000-8000-000000000003" format:"uuid"`
	AllowDuplicates bool      `json:"allow_duplicates" example:"false"`
}

type ImportResult struct {
	ImportCommand

	Status     string      `json:"status"                example:"imported"                             doc:"State."`
	ActivityID *uuid.UUID  `json:"activity_id,omitempty" example:"00000000-0000-4000-8000-000000000001" format:"uuid"`
	Duplicates []Duplicate `json:"duplicates"            doc:"Matches, or null when unavailable."       example:"[]"`
}

type Duplicate struct {
	Activity

	Reason string `json:"reason" example:"This exact activity has already been imported."`
}

type ImportAcceptedResponse struct {
	CacheControl string `header:"Cache-Control" example:"no-store"`
	Body         ImportCommand
}

type ImportStatusResponse struct {
	CacheControl string `header:"Cache-Control" example:"no-store"`
	Body         ImportResult
}

func NewImportCommand(command activities.Command) ImportCommand {
	return ImportCommand{
		ID: command.ID, OwnerID: command.OwnerID, SourceID: command.SourceID,
		AllowDuplicates: command.AllowDuplicates,
	}
}

func NewImportResult(result activities.Result) ImportResult {
	mapped := ImportResult{
		ImportCommand: NewImportCommand(result.Command), Status: result.Status,
		ActivityID: result.ActivityID, Duplicates: lo.Map(result.Duplicates, newDuplicate),
	}
	if result.Duplicates == nil {
		mapped.Duplicates = nil
	}

	return mapped
}

func newDuplicate(row activities.Duplicate, _ int) Duplicate {
	return Duplicate{Activity: NewActivity(row.Activity), Reason: row.Reason}
}
