// Package activityimport defines Move's shared native Temporal import contract.
package activityimport

import (
	"time"

	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/google/uuid"
)

const (
	WorkflowName            = "activity.import"
	DefaultTaskQueue        = "move-activity-import"
	Imported         Status = "imported"
	Unchanged        Status = "unchanged"
	Ignored          Status = "ignored"
)

type Status = string

// Command references an immutable activity file; original bytes never enter history.
// JSON field names remain stable for existing workflow histories.
type Command struct {
	ID       uuid.UUID `json:"id"`
	OwnerID  uuid.UUID `json:"owner_id"`
	FileID uuid.UUID `json:"source_id"`
}

type Input = Command

// ImportInput carries a read-only activity file reference; older commands decode with File unset.
type ImportInput struct {
	Command

	File *ActivityFile `json:"source,omitempty"`
}

func NewInput(ownerID, fileID uuid.UUID) Input {
	return Input{ID: uuid.New(), OwnerID: ownerID, FileID: fileID}
}

func (command Command) WorkflowID() string {
	return WorkflowName + "/" + command.OwnerID.String() + "/" + command.ID.String()
}

// Metadata contains saved activity fields and private intake timing/type evidence, never samples.
type Metadata struct {
	Title    string             `json:"title"`
	Start    time.Time          `json:"start"`
	End      time.Time          `json:"end"`
	Location string             `json:"location"`
	Type     activitytypes.Type `json:"type"`
	RawType  string             `json:"raw_type"`
	Timezone string             `json:"timezone"`
}

// ActivityFile locates the immutable original used to produce Move's saved Activity.
type ActivityFile struct {
	ObjectKey string    `json:"object_key,omitempty"`
	ID        uuid.UUID `json:"id"`
	OwnerID   uuid.UUID `json:"owner_id"`
	Filename  string    `json:"filename"`
	SHA256    string    `json:"sha256"`
	Size      int64     `json:"size"`
}

// Key preserves access to originals retained before object keys were saved.
func (activityFile ActivityFile) Key() string {
	if activityFile.ObjectKey != "" {
		return activityFile.ObjectKey
	}

	return activityFile.ID.String()
}

type Activity struct {
	ID       uuid.UUID          `json:"id"`
	Title    string             `json:"title"`
	Start    time.Time          `json:"start"`
	Location string             `json:"location"`
	Type     activitytypes.Type `json:"type"`
}

type Duplicate struct {
	Activity

	Reason string `json:"reason"`
}

// Result is returned after the import decision has committed.
type Result struct {
	Status     Status      `json:"status"`
	ActivityID *uuid.UUID  `json:"activity_id,omitempty"`
	Duplicates []Duplicate `json:"duplicates"`
}
