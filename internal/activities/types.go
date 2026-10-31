// Package activities owns saved activity metadata, listing and import rules.
package activities

import (
	"context"
	"errors"
	"time"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/google/uuid"
)

var (
	ErrNotFound            = errors.New("import not found")
	ErrInvalidActivityFile = errors.New("activity has no unambiguous activity time")
)

const (
	WorkflowName = activityimport.WorkflowName
	TaskQueue    = activityimport.DefaultTaskQueue
	Imported     = activityimport.Imported
	Ignored      = activityimport.Ignored
	Processing   = "processing"
	Failed       = "failed"
)

type (
	ImportInput  = activityimport.ImportInput
	Command      = activityimport.Command
	Metadata     = activityimport.Metadata
	ActivityFile = activityimport.ActivityFile
	Activity     = activityimport.Activity
	Duplicate    = activityimport.Duplicate
	Result       = activityimport.Result
)

func NewCommand(userID, fileID uuid.UUID) Command {
	return activityimport.NewInput(userID, fileID)
}

// ActivityImport is one submission and its saved processing outcome.
type ActivityImport struct {
	Command
	Result

	Filename  string
	Error     string
	CreatedAt time.Time
}

type ImportFailure struct {
	Command Command
	Message string
}

type Repository interface {
	CreateImport(context.Context, Command) error
	FailImport(context.Context, ImportFailure) error
	Import(context.Context, uuid.UUID, uuid.UUID) (ActivityImport, error)
	CountImports(context.Context, uuid.UUID) (int, error)
	ListImports(context.Context, uuid.UUID, pagination.Params) ([]ActivityImport, error)
	Retain(context.Context, ActivityFile) error
	File(context.Context, uuid.UUID, uuid.UUID) (ActivityFile, error)
	Result(context.Context, uuid.UUID, uuid.UUID) (Result, error)
	SaveActivity(context.Context, Command, Metadata) (Result, error)
	List(context.Context, uuid.UUID, ActivityQuery) ([]Activity, error)
}
