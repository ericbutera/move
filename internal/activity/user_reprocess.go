package activity

import (
	"time"

	"github.com/google/uuid"
)

// UserReprocessScope fixes the owner and creation cutoff for an explicit admin operation.
type UserReprocessScope struct {
	UserID      uuid.UUID `json:"user_id"`
	RequestedBy uuid.UUID `json:"requested_by"`
	Before      time.Time `json:"before"`
	Total       int       `json:"total"`
}

type UserReprocessError struct {
	ActivityID uuid.UUID `json:"activity_id"`
	Message    string    `json:"message"`
}

type UserReprocessResult struct {
	Processed int                  `json:"processed"`
	Failed    int                  `json:"failed"`
	Skipped   int                  `json:"skipped"`
	Phase     string               `json:"phase"     enum:"processing,publishing,finished"`
	Errors    []UserReprocessError `json:"errors"    nullable:"false"`
}

type UserReprocessSummary struct {
	Scope  UserReprocessScope  `json:"scope"`
	Result UserReprocessResult `json:"result"`
}

type UserReprocessStatus struct {
	WorkflowID string                `json:"workflow_id"`
	Status     string                `json:"status"            enum:"not_found,running,completed,partial,failed,cancelled"`
	Message    string                `json:"message,omitempty"`
	Summary    *UserReprocessSummary `json:"summary,omitempty"`
}
