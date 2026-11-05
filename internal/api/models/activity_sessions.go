package models

import (
	"time"

	"github.com/ericbutera/move/internal/activity"
)

// ActivitySession is one saved native leg. Its totals are independent of the parent summary.
type ActivitySession struct {
	SessionIndex   int              `json:"session_index"`
	Sport          activity.Sport   `json:"sport"`
	StartedAt      *time.Time       `json:"started_at"`
	EndedAt        *time.Time       `json:"ended_at"`
	BoundsConflict bool             `json:"bounds_conflict"`
	Metrics        activity.Metrics `json:"metrics"`
}
