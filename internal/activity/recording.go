package activity

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Recording stages gate selection until every required output exists.
const (
	RecordingSamples  = 1
	RecordingDetail   = 2
	RecordingSummary  = 3
	RecordingComplete = 4
)

var (
	ErrIncompleteRecording = errors.New("recording outputs are incomplete")
	ErrInvalidRecording    = errors.New("invalid activity recording")
	ErrNotFound            = errors.New("activity not found")
	ErrInvalidReference    = errors.New("invalid recording reference")
)

// ID is stable across retries and reprocessing of the same owner's source bytes.
func ID(owner uuid.UUID, hash string) uuid.UUID { return uuid.NewSHA1(owner, []byte(hash)) }

// Context records independent recording conditions; coordinates do not imply outdoor travel.
type Context struct {
	Indoor  *bool `json:"indoor"`
	Virtual *bool `json:"virtual"`
	Outdoor *bool `json:"outdoor"`
}

// TypeFields retains source declarations for reprocessing.
type TypeFields struct {
	Vocabulary string `json:"vocabulary"`
	Provider   string `json:"provider,omitempty"`
	Sport      string `json:"sport,omitempty"`
	Subsport   string `json:"subsport,omitempty"`
	SportType  string `json:"sport_type,omitempty"`
	LegacyType string `json:"legacy_type,omitempty"`
	Trainer    *bool  `json:"trainer,omitempty"`
}

// Metrics uses SI units. Timer time excludes pauses; it is not moving time.
type Metrics struct {
	Energy           *float64          `json:"energy_j,omitempty"`
	AverageSpeed     *float64          `json:"average_speed_mps,omitempty"`
	MaxSpeed         *float64          `json:"max_speed_mps,omitempty"`
	AverageHeartRate *float64          `json:"average_heart_rate_bpm,omitempty"`
	MaxHeartRate     *float64          `json:"max_heart_rate_bpm,omitempty"`
	AverageCadence   *float64          `json:"average_cadence_rpm,omitempty"`
	MaxCadence       *float64          `json:"max_cadence_rpm,omitempty"`
	AveragePower     *float64          `json:"average_power_w,omitempty"`
	MaxPower         *float64          `json:"max_power_w,omitempty"`
	Distance         *float64          `json:"distance_m"`
	Elapsed          *float64          `json:"elapsed_seconds"`
	Timer            *float64          `json:"timer_seconds"`
	Moving           *float64          `json:"moving_seconds"`
	Ascent           *float64          `json:"ascent_m"`
	Descent          *float64          `json:"descent_m"`
	Provenance       map[string]string `json:"provenance"`
}

// Summary is compact serving data, separate from the full recording.
type Summary struct {
	Title            string     `json:"title"`
	StartedAt        *time.Time `json:"started_at"`
	EndedAt          *time.Time `json:"ended_at"`
	UTCOffsetSeconds *int       `json:"utc_offset_seconds"`
	Timezone         *string    `json:"timezone"`
	LocationName     *string    `json:"location_name"`
	LocationSource   *string    `json:"location_source"`
	Assisted         *bool      `json:"assisted"`
	Sport            Sport      `json:"sport"`
	Context          Context    `json:"context"`
	Metrics          Metrics    `json:"metrics"`
}

// Sample preserves source order and missing sensors, including samples without GPS.
type Sample struct {
	Time        *time.Time `json:"time"`
	Latitude    *float64   `json:"latitude"`
	Longitude   *float64   `json:"longitude"`
	Elevation   *float64   `json:"elevation_m"`
	Distance    *float64   `json:"distance_m"`
	HeartRate   *float64   `json:"heart_rate_bpm"`
	Cadence     *float64   `json:"cadence_rpm"`
	Power       *float64   `json:"power_w"`
	Speed       *float64   `json:"speed_mps"`
	Temperature *float64   `json:"temperature_c"`
	Break       bool       `json:"break"`
}

// Lap retains explicit lap boundaries and recorded totals.
type Lap struct {
	NativeTimestamp *time.Time `json:"native_timestamp,omitempty"`
	StartedAt       *time.Time `json:"started_at"`
	EndedAt         *time.Time `json:"ended_at"`
	FirstSample     int        `json:"first_sample"`
	SampleCount     int        `json:"sample_count"`
	Metrics         Metrics    `json:"metrics"`
}

// Event retains pause/resume and other FIT events in message order.
type Event struct {
	Time *time.Time `json:"time"`
	Kind string     `json:"kind"`
	Type string     `json:"type"`
}

// Recording is the saved output for one retained source, never a Temporal payload.
type Recording struct {
	// SnapshotID identifies an explicit replacement; it is not part of native content.
	SnapshotID uuid.UUID  `json:"-"`
	TypeFields TypeFields `json:"type_fields"`
	Kind       string     `json:"kind"`
	Source     Source     `json:"source"`
	Timing     *Timing    `json:"timing,omitempty"`
	Summary    Summary    `json:"summary"`
	Samples    []Sample   `json:"samples"`
	Laps       []Lap      `json:"laps"`
	Events     []Event    `json:"events"`
	Sessions   []Session  `json:"sessions,omitempty"`
}

// Reference names a completed object for downstream Activities.
type Reference struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	RecordingID uuid.UUID
	SHA256      string
}

// Saved contains only public summary data; object references stay worker-owned.
type Saved struct {
	Summary

	ID                       uuid.UUID              `json:"id"`
	HasRoute                 bool                   `json:"has_route"`
	RelativeEffort           *float64               `json:"relative_effort,omitempty"            doc:"Estimated points."`
	RelativeEffortMethod     string                 `json:"relative_effort_method,omitempty"     doc:"Estimation method."`
	HasPreview               bool                   `json:"has_preview,omitempty"`
	AchievementCount         *int                   `json:"achievement_count,omitempty"`
	AchievementsCalculatedAt *time.Time             `json:"achievements_calculated_at,omitempty"`
	AchievementHighlights    []AchievementHighlight `json:"achievement_highlights,omitempty"     nullable:"false"`
}

// Source is the durable artifact schema, separate from Temporal's existing Import wire payload.
type Source struct {
	Source   string `json:"source,omitempty"    example:"strava" doc:"Input origin, such as file or strava."`
	SourceID string `json:"source_id,omitempty" example:"12345"  doc:"Producer activity ID, stable across updates."`

	UserID           uuid.UUID        `json:"user_id"`
	RawActivity      string           `json:"raw_activity"`
	SHA256           string           `json:"sha256"`
	OriginalFilename string           `json:"original_filename"`
	Metadata         *ObjectReference `json:"metadata,omitempty"`
}

func (source Import) Descriptor() Source {
	return Source(source)
}
