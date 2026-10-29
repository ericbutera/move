// Package strava owns the provider-specific operations and their Temporal workflows.
package strava

import (
	"context"

	"github.com/google/uuid"
	"github.com/samber/mo"
)

const (
	SyncWorkflowName    = "strava.sync"
	CaptureWorkflowName = "strava.activity"
	ChangeWorkflowName  = "strava.activity.change"
	WebhookWorkflowName = "strava.webhook"
	PageActivityName    = "strava.list"
	CaptureActivityName = "strava.capture"
	DefaultTaskQueue    = "move-strava"
	DefaultPageSize     = 100
	MaxPageSize         = 200
	DefaultPagesPerRun  = 5
)

type Scope struct {
	OwnerID      uuid.UUID `json:"owner_id"`
	ConnectionID uuid.UUID `json:"connection_id"`
	CommandID    uuid.UUID `json:"command_id"`
}

type CaptureInput struct {
	Scope

	ActivityID int64 `json:"activity_id"`
}

type SyncInput struct {
	Scope

	After       int64 `json:"after"`
	Before      int64 `json:"before"`
	NextPage    int   `json:"next_page"`
	PageSize    int   `json:"page_size"`
	PagesPerRun int   `json:"pages_per_run"`
}

type PageInput struct {
	Scope

	After  int64 `json:"after"`
	Before int64 `json:"before"`
	Page   int   `json:"page"`
	Size   int   `json:"size"`
}

type SyncResult struct {
	Status    WorkflowStatus `json:"status"`
	Imported  int            `json:"imported"`
	Unchanged int            `json:"unchanged"`
}

// MoveAPI is the persistence boundary; only Activities call it.
type MoveAPI interface {
	Connection(context.Context, Scope) (Credentials, error)
	FindCapture(context.Context, CaptureInput) (mo.Option[SourceReference], error)
	SaveCapture(context.Context, CaptureInput, CaptureBody) (SourceReference, error)
}
