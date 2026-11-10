// Package reports summarizes saved activity metrics without reconstructing missing observations.
package reports

import (
	"errors"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

const MaxActivities = 20000

var (
	ErrLimit       = errors.New("report exceeds 20,000 activities; choose a narrower date range or fewer activity types")
	ErrBuckets     = errors.New("report exceeds 366 chart periods; choose monthly or yearly grouping")
	ErrUnavailable = errors.New("some activity summaries are being updated; try the report again after processing completes")
)

type Entry struct {
	ID               uuid.UUID      `json:"id"`
	Title            string         `json:"title"`
	Sport            activity.Sport `json:"sport"`
	StartedAt        *time.Time     `json:"started_at"`
	UTCOffsetSeconds int            `json:"utc_offset_seconds"`
	Distance         *float64       `json:"distance_m"`
	Ascent           *float64       `json:"ascent_m"`
	Moving           *float64       `json:"moving_seconds"`
	Timer            *float64       `json:"timer_seconds"`
	Elapsed          *float64       `json:"elapsed_seconds"`
	AverageHR        *float64       `json:"average_heart_rate_bpm"`
	MaxHR            *float64       `json:"max_heart_rate_bpm"`
}

type Metric struct {
	Value *float64 `json:"value"`
	Known int      `json:"known"`
}

type Totals struct {
	Activities      int    `json:"activities"`
	Distance        Metric `json:"distance"`
	AverageDistance Metric `json:"average_distance"`
	Ascent          Metric `json:"ascent"`
	Time            Metric `json:"time"`
	AverageHR       Metric `json:"average_hr"`
	MaxHR           Metric `json:"max_hr"`
}

type Year struct {
	Totals

	Year int `json:"year"`
}

type ReportPoint struct {
	Period     string              `json:"period"`
	Values     map[string]*float64 `json:"values"`
	Known      map[string]int      `json:"known"`
	Activities map[string]int      `json:"activities"`
}

type Result struct {
	Totals  Totals           `json:"totals"`
	Years   []Year           `json:"years"   nullable:"false"`
	Points  []ReportPoint    `json:"points"  nullable:"false"`
	Sports  []activity.Sport `json:"sports"  nullable:"false"`
	Undated int              `json:"undated"`
}

func (entry Entry) Duration(basis string) *float64 {
	switch basis {
	case "elapsed":
		return entry.Elapsed
	case "timer":
		return entry.Timer
	default:
		return entry.Moving
	}
}

func (totals Totals) Metric(report string) Metric {
	switch report {
	case "average-heart-rate":
		return totals.AverageHR
	case "max-heart-rate":
		return totals.MaxHR
	case "total-activity-time":
		return totals.Time
	case "total-ascent":
		return totals.Ascent
	case "cycling-activities":
		return Metric{Value: new(float64(totals.Activities)), Known: totals.Activities}
	default:
		return totals.Distance
	}
}
