// Package fitness defines the saved cycling load and daily fitness model.
package fitness

import (
	"math"
	"time"

	"github.com/ericbutera/move/internal/activity"
)

const (
	MethodDurationAssumption      = "duration-assumption"
	MethodHeartRateDefaultMaximum = "heart-rate-default-maximum"
	MethodHeartRateRatio          = "heart-rate-ratio"

	FitnessDays = 42.0
	FatigueDays = 7.0
)

type Load struct {
	Day    time.Time
	Value  float64
	Method string
}

type Day struct {
	Date           string  `json:"date"`
	TrainingLoad   float64 `json:"training_load"`
	ActivityCount  int     `json:"activity_count"`
	EstimatedCount int     `json:"estimated_count"`
	Fitness        float64 `json:"fitness"`
	Fatigue        float64 `json:"fatigue"`
	Form           float64 `json:"form"`
}

// Estimate matches Bike's duration/heart-rate estimate. Missing heart rate uses
// an explicitly labeled 0.6 intensity assumption, never a fabricated sensor value.
func Estimate(saved activity.Saved) *Load {
	if !saved.Sport.IsCycling() || saved.StartedAt == nil {
		return nil
	}

	seconds := positive(saved.Metrics.Moving)
	if seconds == nil {
		seconds = positive(saved.Metrics.Elapsed)
	}

	if seconds == nil {
		return nil
	}

	ratio, method := 0.6, MethodDurationAssumption

	if average := positive(saved.Metrics.AverageHeartRate); average != nil {
		maximum := positive(saved.Metrics.MaxHeartRate)
		denominator := 190.0
		method = MethodHeartRateDefaultMaximum

		if maximum != nil {
			denominator = *maximum
			method = MethodHeartRateRatio
		}

		ratio = math.Max(0.35, math.Min(1, *average/denominator))
	}

	return &Load{Day: UTCDate(*saved.StartedAt), Value: estimatedLoadPoints(*seconds, ratio), Method: method}
}

// estimatedLoadPoints scales duration by the squared intensity ratio, using 100 points per hour at full intensity.
func estimatedLoadPoints(durationSeconds, intensityRatio float64) float64 {
	const fullIntensityPointsPerHour = 100.0

	durationHours := durationSeconds / time.Hour.Seconds()
	intensityWeight := intensityRatio * intensityRatio

	return durationHours * fullIntensityPointsPerHour * intensityWeight
}

func positive(value *float64) *float64 {
	if value == nil || math.IsNaN(*value) || math.IsInf(*value, 0) || *value <= 0 {
		return nil
	}

	return value
}

func UTCDate(value time.Time) time.Time {
	utc := value.UTC()

	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}

// Advance emits every calendar day, including zero-load rest days, from a saved seed.
func Advance(start, end time.Time, loads map[string]Day, seed Day) []Day {
	result := []Day{}

	for current := UTCDate(start); !current.After(UTCDate(end)); current = current.AddDate(0, 0, 1) {
		day := loads[current.Format(time.DateOnly)]
		day.Date = current.Format(time.DateOnly)
		day.Fitness = seed.Fitness + (day.TrainingLoad-seed.Fitness)/FitnessDays
		day.Fatigue = seed.Fatigue + (day.TrainingLoad-seed.Fatigue)/FatigueDays
		day.Form = day.Fitness - day.Fatigue
		result = append(result, day)
		seed = day
	}

	return result
}
