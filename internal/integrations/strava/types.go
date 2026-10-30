// Package strava routes gateway intent through deferred Temporal workflows.
package strava

import "github.com/google/uuid"

const (
	SyncWorkflowName    = "strava.sync"
	CaptureWorkflowName = "strava.activity"
	ChangeWorkflowName  = "strava.activity.change"
	WebhookWorkflowName = "strava.webhook"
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

type SyncResult struct {
	Status    WorkflowStatus `json:"status"`
	Imported  int            `json:"imported"`
	Unchanged int            `json:"unchanged"`
}
