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
	Ignored          Status = "ignored"
)

type Status = string

// Command identifies an immutable ActivityFile; original bytes never enter history.
type Command struct {
	ID             uuid.UUID `json:"id"`
	UserID         uuid.UUID `json:"user_id"`
	ActivityFileID uuid.UUID `json:"activity_file_id"`
}

// ImportInput identifies the immutable ActivityFile to parse.
type ImportInput struct {
	Command

	ActivityFile ActivityFile `json:"activity_file"`
}

func NewCommand(userID, activityFileID uuid.UUID) Command {
	return Command{ID: uuid.New(), UserID: userID, ActivityFileID: activityFileID}
}

func (command Command) WorkflowID() string {
	return WorkflowName + "/" + command.UserID.String() + "/" + command.ID.String()
}

// ParsedActivity is the canonical activity data read from an ActivityFile before its import decision.
type ParsedActivity struct {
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
	ObjectKey string    `json:"object_key"`
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Filename  string    `json:"filename"`
	SHA256    string    `json:"sha256"`
	Size      int64     `json:"size"`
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
