package models

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// ActivityAnalysis is the detail-card contract for one selected recording.
// Saved projections and their availability belong to one selected recording and checksum.
type ActivityAnalysis struct {
	SessionCount         int                     `json:"session_count,omitempty"`
	Sessions             []ActivitySession       `json:"sessions"                          nullable:"false"`
	HeartRateZonesError  *string                 `json:"heart_rate_zones_error,omitempty"`
	HeartRateZoneSummary *ActivityZoneSummary    `json:"heart_rate_zone_summary,omitempty"`
	ClimbsError          *string                 `json:"climbs_error,omitempty"`
	ClimbCount           int                     `json:"climb_count"`
	ViewsError           *string                 `json:"views_error,omitempty"`
	MatchingError        *string                 `json:"matching_error,omitempty"`
	FitnessError         *string                 `json:"fitness_error,omitempty"`
	Status               AnalysisStatus          `json:"status"`
	RecordingSHA256      string                  `json:"recording_sha256"`
	SegmentEffortCount   int                     `json:"segment_effort_count,omitempty"`
	LapCount             int                     `json:"lap_count,omitempty"`
	RecordingID          uuid.UUID               `json:"recording_id"`
	SegmentEfforts       []ActivitySegmentEffort `json:"segment_efforts"                   nullable:"false"`
	Climbs               []ActivityClimb         `json:"climbs"                            nullable:"false"`
	HeartRateZones       []ActivityHeartRateZone `json:"heart_rate_zones"                  nullable:"false"`
	ChartPoints          []ActivityChartPoint    `json:"chart_points"                      nullable:"false"`
	Laps                 []ActivityLap           `json:"laps"                              nullable:"false"`
}

type ActivitySegmentEffort struct {
	EarnedOverallRank   *int      `json:"earned_overall_rank,omitempty" minimum:"1"                       maximum:"10"`
	EarnedPersonalRank  *int      `json:"earned_personal_rank"          minimum:"1"                       maximum:"10"`
	MaxHeartRateBPM     *float64  `json:"max_heart_rate_bpm"`
	Award               *string   `json:"award"`
	PlaybackStatus      string    `json:"playback_status"               enum:"pending,ready,empty,failed"`
	ID                  uuid.UUID `json:"id"`
	SegmentID           uuid.UUID `json:"segment_id"`
	Title               string    `json:"title"`
	DurationSeconds     *float64  `json:"duration_seconds"`
	DistanceM           *float64  `json:"distance_m"`
	AscentM             *float64  `json:"ascent_m"`
	AverageGradePercent *float64  `json:"average_grade_percent"`
	OverallRank         *int      `json:"overall_rank"`
	PersonalRank        *int      `json:"personal_rank"`
	FirstSample         int       `json:"first_sample"`
	LastSample          int       `json:"last_sample"`
}

type ActivityClimb struct {
	ActivityID          uuid.UUID `json:"activity_id"`
	Sequence            int       `json:"sequence"`
	FirstSample         int       `json:"first_sample"`
	LastSample          int       `json:"last_sample"`
	ProgressPart        int       `json:"progress_part"`
	GainM               float64   `json:"gain_m"`
	ID                  string    `json:"id"`
	StartDistanceM      *float64  `json:"start_distance_m"`
	EndDistanceM        *float64  `json:"end_distance_m"`
	DistanceM           *float64  `json:"distance_m"`
	AscentM             *float64  `json:"ascent_m"`
	AverageGradePercent *float64  `json:"average_grade_percent"`
	DurationSeconds     *float64  `json:"duration_seconds"`
	Category            *string   `json:"category"`
}

type ActivityHeartRateZone activity.HeartRateZone

type ActivityChartPoint activity.ChartPoint

type ActivityLap struct {
	MovingSeconds       *float64 `json:"moving_seconds"`
	AscentM             *float64 `json:"ascent_m"`
	DescentM            *float64 `json:"descent_m"`
	TimerSeconds        *float64 `json:"timer_seconds"`
	EnergyJ             *float64 `json:"energy_j"`
	MaxSpeedMPS         *float64 `json:"max_speed_mps"`
	AverageCadenceRPM   *float64 `json:"average_cadence_rpm"`
	MaxCadenceRPM       *float64 `json:"max_cadence_rpm"`
	AveragePowerW       *float64 `json:"average_power_w"`
	MaxPowerW           *float64 `json:"max_power_w"`
	LapIndex            int      `json:"lap_index"`
	Title               string   `json:"title"`
	DurationSeconds     *float64 `json:"duration_seconds"`
	DistanceM           *float64 `json:"distance_m"`
	AverageSpeedMPS     *float64 `json:"average_speed_mps"`
	AverageHeartRateBPM *float64 `json:"average_heart_rate_bpm"`
	MaxHeartRateBPM     *float64 `json:"max_heart_rate_bpm"`
}

type ActivityAnalysisResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         ActivityAnalysis
}

func EmptyActivityAnalysis(recordingID uuid.UUID) ActivityAnalysis {
	return ActivityAnalysis{
		RecordingID: recordingID,
		Status: AnalysisStatus{
			Signals: "pending", Segments: "pending", EffortViews: "pending",
			Laps: "pending", Climbs: "pending", HeartRateZones: "pending",
		},
		SegmentEfforts: []ActivitySegmentEffort{}, Climbs: []ActivityClimb{},
		Sessions:       []ActivitySession{},
		HeartRateZones: []ActivityHeartRateZone{}, ChartPoints: []ActivityChartPoint{}, Laps: []ActivityLap{},
	}
}
