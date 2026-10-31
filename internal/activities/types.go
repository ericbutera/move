// Package activities owns saved activity metadata, listing and import rules.
package activities

import (
	"context"
	"errors"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/google/uuid"
)

var (
	ErrNotFound      = errors.New("import not found")
	ErrInvalidSource = errors.New("activity has no unambiguous activity time")
)

const (
	WorkflowName      = activityimport.WorkflowName
	TaskQueue         = activityimport.DefaultTaskQueue
	Imported          = activityimport.Imported
	RejectedDuplicate = activityimport.RejectedDuplicate
)

type (
	Command   = activityimport.Command
	Metadata  = activityimport.Metadata
	Source    = activityimport.Source
	Activity  = activityimport.Activity
	Duplicate = activityimport.Duplicate
	Result    = activityimport.Result
)

func NewCommand(ownerID, sourceID uuid.UUID, allowDuplicates bool) Command {
	return activityimport.NewInput(ownerID, sourceID, allowDuplicates)
}

type Repository interface {
	Retain(context.Context, Source) error
	Source(context.Context, uuid.UUID, uuid.UUID) (Source, error)
	Result(context.Context, Command) (Result, error)
	SaveActivity(context.Context, Command, Metadata) (Result, error)
	List(context.Context, uuid.UUID, ActivityQuery) ([]Activity, error)
}
