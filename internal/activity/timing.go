package activity

import "time"

// Timing retains native FIT bounds and the evidence used for the selected instants.
// It is worker-owned lineage, separate from the public saved summary.
type Timing struct {
	NativeStartedAt *time.Time `json:"native_started_at"`
	NativeEndedAt   *time.Time `json:"native_ended_at"`
	StartSource     string     `json:"start_source"`
	EndSource       string     `json:"end_source"`
	BoundsConflict  bool       `json:"bounds_conflict"`
	ElapsedConflict bool       `json:"elapsed_conflict"`
}
