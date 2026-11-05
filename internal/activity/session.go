package activity

import "time"

// Session retains a source-order native declaration and its owned row ranges.
// Native times and metrics remain separate from repaired parent bounds and provider metadata.
type Session struct {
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
