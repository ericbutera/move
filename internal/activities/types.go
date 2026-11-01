// Package activities owns ActivityFiles, parsed activities, saved activities and import rules.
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
	ImportInput    = activityimport.ImportInput
	Command        = activityimport.Command
	ParsedActivity = activityimport.ParsedActivity
	ActivityFile   = activityimport.ActivityFile
	Activity       = activityimport.Activity
	Duplicate      = activityimport.Duplicate
	Result         = activityimport.Result
)

func NewCommand(userID, fileID uuid.UUID) Command {
	return activityimport.NewCommand(userID, fileID)
}

// ActivityImport is one submission and its saved activity import result.
type ActivityImport struct {
	Command
	Result

	Filename  string
	Error     string
	CreatedAt time.Time
}

type ImportFailure struct {
	Command Command `json:"command"`
	Message string  `json:"message"`
}

type Repository interface {
	CreateImport(context.Context, Command) error
	FailImport(context.Context, ImportFailure) error
	Import(context.Context, uuid.UUID, uuid.UUID) (ActivityImport, error)
	CountImports(context.Context, uuid.UUID) (int, error)
	ListImports(context.Context, uuid.UUID, pagination.Params) ([]ActivityImport, error)
	SaveActivityFile(context.Context, ActivityFile) error
	ActivityFile(context.Context, uuid.UUID, uuid.UUID) (ActivityFile, error)
	SaveActivity(context.Context, Command, ParsedActivity) (Result, error)
	List(context.Context, uuid.UUID, ActivityQuery) ([]Activity, error)
}
