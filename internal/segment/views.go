package segment

import (
	"time"

	"github.com/google/uuid"
)

// EffortPoint is a saved, bounded observation within one verified traversal.
type EffortPoint struct {
	SampleNo       *int     `json:"sample_no"`
	Break          bool     `json:"break_before"`
	CadenceRPM     *float64 `json:"cadence_rpm"`
	Progress       float64  `json:"progress"`
	ElapsedSeconds float64  `json:"elapsed_seconds"`
	Latitude       float64  `json:"latitude"`
	Longitude      float64  `json:"longitude"`
	ElevationM     *float64 `json:"elevation_m"`
	HeartRateBPM   *float64 `json:"heart_rate_bpm"`
	PowerW         *float64 `json:"power_w"`
	SpeedMPS       *float64 `json:"speed_mps"`
}

// Attempt joins one saved effort to its currently selected activity.
type Attempt struct {
	OverallRank         *int          `json:"overall_rank,omitempty"        minimum:"1"      maximum:"10"`
	EarnedOverallRank   *int          `json:"earned_overall_rank,omitempty" minimum:"1"      maximum:"10"`
	AthleteName         string        `json:"athlete_name,omitempty"`
	IsOwner             bool          `json:"is_owner,omitempty"`
	EarnedPersonalRank  *int          `json:"earned_personal_rank"          minimum:"1"      maximum:"10"`
	AscentM             *float64      `json:"ascent_m"`
	AverageGradePercent *float64      `json:"average_grade_percent"`
	ID                  uuid.UUID     `json:"id"`
	ActivityID          uuid.UUID     `json:"activity_id"`
	Title               string        `json:"title"`
	StartedAt           *time.Time    `json:"started_at"`
	DurationSeconds     *float64      `json:"duration_seconds"`
	DistanceM           float64       `json:"distance_m"`
	Rank                *int          `json:"rank"`
	Award               *string       `json:"award"`
	Points              []EffortPoint `json:"points"                        nullable:"false"`
}
