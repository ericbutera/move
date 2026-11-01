// Package activityimport defines the compact inputs shared by intake workflows.
package activityimport

import "github.com/google/uuid"

const (
	TaskQueue            = "activity-import"
	Workflow             = "activity.import"
	ManualWorkflow       = "upload.manual"
	StoreSourceActivity  = "activity.store-source"
	CreateRecordActivity = "activity.create-record"
)

// Input references a staged original; file bytes never enter workflow history.
type Input struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Filename  string
	ObjectKey string
	Size      int64
}

func (input Input) SourceKey() string {
	return "activities/" + input.UserID.String() + "/" + input.ID.String() + "/" + input.Filename
}
