package models

import (
	"github.com/ericbutera/move/internal/activities"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

type SubmitImportRequest struct {
	Body struct {
		FileID uuid.UUID `json:"source_id" format:"uuid" doc:"Retained original to process."`
	}
}
type ImportStatusRequest struct {
	ImportID uuid.UUID `path:"id" format:"uuid"`
}
type ImportCommand struct {
	ID       uuid.UUID `json:"id"        format:"uuid" doc:"Processing attempt."`
	OwnerID  uuid.UUID `json:"owner_id"  format:"uuid"`
	FileID uuid.UUID `json:"source_id" format:"uuid"`
}
type ImportResult struct {
	Status     string      `json:"status"                example:"ignored"                   doc:"Import outcome."`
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
type ImportStatusResponse struct {
	CacheControl string `header:"Cache-Control" example:"no-store"`
	Body         ImportResult
}

func NewImportCommand(command activities.Command) ImportCommand {
	return ImportCommand{ID: command.ID, OwnerID: command.OwnerID, FileID: command.FileID}
}

func NewImportResult(result activities.Result) ImportResult {
	return ImportResult{
		Status: result.Status, ActivityID: result.ActivityID, Duplicates: lo.Map(result.Duplicates, newDuplicate),
	}
}

func newDuplicate(row activities.Duplicate, _ int) Duplicate {
	return Duplicate{Activity: NewActivity(row.Activity), Reason: row.Reason}
}
