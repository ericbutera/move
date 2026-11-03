package activity

import (
	"time"

	"github.com/google/uuid"
)

// Upload is a durable receipt for one manual file, without a private object reference.
type Upload struct {
	ID         uuid.UUID  `json:"id"`
	Filename   string     `json:"filename"`
	SizeBytes  int64      `json:"size_bytes"`
	CreatedAt  time.Time  `json:"created_at"`
	Status     string     `json:"status"      enum:"queued,processing,completed,failed,cancelled"`
	Message    *string    `json:"message"`
	ActivityID *uuid.UUID `json:"activity_id" nullable:"true"`
}

// UploadOutcome is compact workflow bookkeeping; no file bytes or stack traces.
type UploadOutcome struct {
	Owner      uuid.UUID
	ID         uuid.UUID
	Status     string
	Message    *string
	ActivityID *uuid.UUID
}
