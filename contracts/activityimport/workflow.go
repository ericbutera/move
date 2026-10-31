// Package activityimport defines Move's shared native Temporal import contract.
package activityimport

import (
	"time"

	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/google/uuid"
)

const (
	WorkflowName             = "activity.import"
	DefaultTaskQueue         = "move-activity-import"
	Imported          Status = "imported"
	Unchanged         Status = "unchanged"
	RejectedDuplicate Status = "rejected_duplicate"
)

const allowDuplicatesIdentity = "allow-duplicates"

type Status = string

// Command references an immutable activity file; original bytes never enter history.
// JSON field names remain stable for existing workflow histories.
type Command struct {
	ID              uuid.UUID `json:"id"`
	UserID          uuid.UUID `json:"owner_id"`
	FileID          uuid.UUID `json:"source_id"`
	AllowDuplicates bool      `json:"allow_duplicates"`
}

type Input = Command

func NewInput(userID, fileID uuid.UUID, allowDuplicates bool) Input {
	id := fileID
	if allowDuplicates {
		id = uuid.NewSHA1(fileID, []byte(allowDuplicatesIdentity))
	}

	return Input{ID: id, UserID: userID, FileID: fileID, AllowDuplicates: allowDuplicates}
}

func (command Command) WorkflowID() string {
	return WorkflowName + "/" + command.UserID.String() + "/" + command.ID.String()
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

type ActivityFile struct {
	ID       uuid.UUID `json:"id"`
	UserID   uuid.UUID `json:"owner_id"`
	Filename string    `json:"filename"`
	SHA256   string    `json:"sha256"`
	Size     int64     `json:"size"`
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
	Command

	Status     Status      `json:"status"`
	ActivityID *uuid.UUID  `json:"activity_id,omitempty"`
	Duplicates []Duplicate `json:"duplicates"`
}

func (result Result) Matches(input Input) bool {
	terminal := result.Status == Imported || result.Status == Unchanged || result.Status == RejectedDuplicate

	return result.Command == input && terminal
}
