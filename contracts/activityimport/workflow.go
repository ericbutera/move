// Package activityimport defines the shared activity-import workflow boundary.
package activityimport

import "github.com/google/uuid"

const (
	WorkflowName            = "activity.import"
	DefaultTaskQueue        = "move-activity-import"
	Imported         Status = "imported"
	Unchanged        Status = "unchanged"
)

type Status string

// Input refers to an immutable retained source; it contains no provider payload or credential.
type Input struct {
	OwnerID  uuid.UUID `json:"owner_id"`
	SourceID uuid.UUID `json:"source_id"`
	Revision string    `json:"revision"`
}

// Result is returned only after the importer has committed its required outputs.
type Result struct {
	Input

	Status Status `json:"status"`
}

func (result Result) Matches(input Input) bool {
	return result.Input == input && (result.Status == Imported || result.Status == Unchanged)
}
