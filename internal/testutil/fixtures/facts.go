package fixtures

import (
	"time"

	"github.com/ericbutera/move/internal/activity"
)

// Fixture pins independently inspected source facts rather than snapshotting the production normalizer.
type Fixture struct {
	NativeTimestamp *time.Time      `json:"native_timestamp,omitempty"`
	File            string          `json:"file"`
	Bytes           int             `json:"bytes"`
	SHA256          string          `json:"sha256"`
	Title           string          `json:"title"`
	Samples         int             `json:"samples"`
	TrackSegments   int             `json:"track_segments"`
	Sessions        int             `json:"sessions"`
	Laps            int             `json:"laps"`
	Events          int             `json:"events"`
	Timed           int             `json:"timed_samples"`
	GPS             int             `json:"gps_samples"`
	HeartRate       int             `json:"heart_rate_samples"`
	Cadence         int             `json:"cadence_samples"`
	Power           int             `json:"power_samples"`
	Sport           activity.Sport  `json:"sport"`
	StartedAt       *time.Time      `json:"started_at"`
	EndedAt         *time.Time      `json:"ended_at"`
	Offset          *int            `json:"utc_offset_seconds"`
	Distance        *float64        `json:"recorded_distance_m"`
	Elapsed         *float64        `json:"recorded_elapsed_seconds"`
	Timer           *float64        `json:"recorded_timer_seconds"`
	Moving          *float64        `json:"recorded_moving_seconds"`
	Ascent          *float64        `json:"recorded_ascent_m"`
	Descent         *float64        `json:"recorded_descent_m"`
	First           activity.Sample `json:"first_sample"`
	Last            activity.Sample `json:"last_sample"`
	SamplesSHA256   string          `json:"samples_sha256"`
	Diagnostics     string          `json:"diagnostics,omitempty"`
}
