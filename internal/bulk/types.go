// Package bulk owns archive jobs independently of single-activity uploads.
package bulk

import (
	"context"
	"errors"
	"time"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/ericbutera/move/internal/bulk/archive"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/google/uuid"
)

type Provider string

const (
	Garmin          Provider = "garmin"
	Strava          Provider = "strava"
	TaskQueue                = "move-bulk-import"
	GarminWorkflow           = "bulk.garmin.import.v1"
	StravaWorkflow           = "bulk.strava.import.v1"
	Uploading                = "uploading"
	Scanning                 = "scanning"
	Processing               = "processing"
	Completed                = "completed"
	Failed                   = "failed"
	Pending                  = "pending"
	InvalidActivity          = "bulk_invalid_activity"
	InvalidArchive           = "bulk_invalid_archive"
	FailureLimit             = "bulk_failure_limit"
)

var (
	ErrNotFound   = errors.New("bulk import not found")
	ErrRunning    = errors.New("bulk import is still running or closing; retry after it finishes")
	ErrIncomplete = errors.New("finish transferring the archive before starting bulk import")
	ErrProvider   = errors.New("choose a supported Garmin or Strava export")
	ErrProgress   = errors.New("bulk import progress does not match its saved inventory")
)

type Key struct {
	ID      uuid.UUID `json:"id"`
	OwnerID uuid.UUID `json:"owner_id"`
}

func (key Key) WorkflowID() string { return "bulk/" + key.OwnerID.String() + "/" + key.ID.String() }

type Job struct {
	Key

	Filename    string             `json:"filename"`
	Provider    Provider           `json:"provider"`
	Status      string             `json:"status"`
	AttemptID   string             `json:"attempt_id"`
	Error       string             `json:"error"`
	Scan        archive.Checkpoint `json:"-"`
	Inventoried bool               `json:"inventoried"`
	Next        int                `json:"next"`
	CreatedAt   time.Time          `json:"created_at"`
}

type Item struct {
	Key

	JobID     uuid.UUID              `json:"job_id"`
	AttemptID string                 `json:"attempt_id"`
	Sequence  int                    `json:"sequence"`
	Entry     archive.Entry          `json:"entry"`
	Status    string                 `json:"status"`
	Error     string                 `json:"error"`
	Result    *activityimport.Result `json:"result,omitempty"`
}

type Progress struct {
	Job        Job `json:"job"`
	Total      int `json:"total"`
	Processed  int `json:"processed"`
	Imported   int `json:"imported"`
	Duplicates int `json:"duplicates"`
	Failed     int `json:"failed"`
}

func (progress Progress) ExceedsFailureLimit() bool { return progress.Failed*100 > progress.Total*2 }

type Run struct {
	Key

	Resume    bool
	AttemptID string
}
type Outcome struct {
	Item   Item
	Result *activityimport.Result
	Error  string
}
type Final struct {
	Key

	AttemptID string
	Status    string
	Error     string
	Reason    string
}

type Repository interface {
	Create(context.Context, Job) error
	Job(context.Context, Key) (Job, error)
	Begin(context.Context, Run) (Progress, error)
	SaveInventory(context.Context, Run, archive.Batch) error
	InventoryComplete(context.Context, Run) (Progress, error)
	Progress(context.Context, Key) (Progress, error)
	Pending(context.Context, Key, int) ([]Item, error)
	Item(context.Context, Key) (Item, error)
	ReserveSource(context.Context, Item, int64) error
	SaveOutcome(context.Context, Outcome) (Progress, error)
	Finish(context.Context, Final) error
	Count(context.Context, uuid.UUID) (int, error)
	List(context.Context, uuid.UUID, pagination.Params) ([]Progress, error)
	CountItems(context.Context, Key) (int, error)
	Items(context.Context, Key, pagination.Params) ([]Item, error)
}
