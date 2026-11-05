package activity

import "time"

// MaxSessions bounds native declarations and full producer reads.
const MaxSessions = 1000

// Session retains a source-order native declaration and its owned row ranges.

type Session struct {
	NormalizedSport Sport      `json:"normalized_sport"`
	Context         Context    `json:"context"`
	Assisted        *bool      `json:"assisted"`
	BoundsConflict  bool       `json:"bounds_conflict"`
	NativeIndex     *int       `json:"native_index"`
	NativeFirstLap  *int       `json:"native_first_lap"`
	NativeLapCount  *int       `json:"native_lap_count"`
	Sport           string     `json:"sport"`
	Subsport        string     `json:"subsport"`
	StartedAt       *time.Time `json:"started_at"`
	NativeTimestamp *time.Time `json:"native_timestamp"`
	EndedAt         *time.Time `json:"ended_at"`
	FirstSample     int        `json:"first_sample"`
	SampleCount     int        `json:"sample_count"`
	FirstLap        int        `json:"first_lap"`
	LapCount        int        `json:"lap_count"`
	FirstEvent      int        `json:"first_event"`
	EventCount      int        `json:"event_count"`
	Metrics         Metrics    `json:"metrics"`
}

// Summary exposes the saved session classification and native declarations to producers.
func (session Session) Summary() Summary {
	return Summary{
		Sport: session.NormalizedSport, Context: session.Context, Assisted: session.Assisted,
		StartedAt: session.StartedAt, EndedAt: session.EndedAt, Metrics: session.Metrics,
	}
}
