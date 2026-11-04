package segment

import "time"

// Statistics describes the last completed publication, not an in-progress import.
type Statistics struct {
	EffortCount      int       `json:"effort_count"`
	TimedEffortCount int       `json:"timed_effort_count"`
	BestSeconds      *float64  `json:"best_seconds"`
	CalculatedAt     time.Time `json:"calculated_at"`
}

// Standings consumes durations in ascending order. Invalid or missing durations
// remain attempts but cannot establish a rank or personal best.
type Standings struct {
	Statistics

	previous float64
	rank     int
}

func (standings *Standings) Add(seconds *float64) int {
	standings.EffortCount++

	if seconds == nil || !validDuration(*seconds) {
		return 0
	}

	standings.TimedEffortCount++

	if standings.BestSeconds == nil {
		standings.BestSeconds = new(*seconds)
	}

	if standings.previous != *seconds {
		standings.rank = standings.TimedEffortCount
		standings.previous = *seconds
	}

	return standings.rank
}
