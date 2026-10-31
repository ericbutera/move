// Package activities owns saved activity metadata, listing and import rules.
package activities

import (
	"context"
	"errors"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/google/uuid"
)

var (
	ErrNotFound            = errors.New("import not found")
	ErrInvalidActivityFile = errors.New("activity has no unambiguous activity time")
)

const (
	WorkflowName      = activityimport.WorkflowName
	TaskQueue         = activityimport.DefaultTaskQueue
	Imported          = activityimport.Imported
	RejectedDuplicate = activityimport.RejectedDuplicate
)

type (
	Command      = activityimport.Command
	Metadata     = activityimport.Metadata
	ActivityFile = activityimport.ActivityFile
	Activity     = activityimport.Activity
	Duplicate    = activityimport.Duplicate
	Result       = activityimport.Result
)

func NewCommand(userID, fileID uuid.UUID, allowDuplicates bool) Command {
	return activityimport.NewInput(userID, fileID, allowDuplicates)
}

type Repository interface {
	Retain(context.Context, ActivityFile) error
	File(context.Context, uuid.UUID, uuid.UUID) (ActivityFile, error)
	Result(context.Context, Command) (Result, error)
	SaveActivity(context.Context, Command, Metadata) (Result, error)
	List(context.Context, uuid.UUID, ActivityQuery) ([]Activity, error)
}
