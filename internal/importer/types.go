// Package importer implements metadata publication independently of acquisition.
package importer

import (
	"context"
	"errors"
	"time"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/google/uuid"
)

var (
	ErrNotFound      = errors.New("import not found")
	ErrInvalidSource = errors.New("recording has no unambiguous activity time")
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

type Cursor struct {
	Start time.Time `json:"start"`
	ID    uuid.UUID `json:"id"`
}

type Repository interface {
	Retain(context.Context, Source) error
	Source(context.Context, uuid.UUID, uuid.UUID) (Source, error)
	Result(context.Context, Command) (Result, error)
	Publish(context.Context, Command, Metadata) (Result, error)
	List(context.Context, uuid.UUID, Cursor) ([]Activity, error)
}
