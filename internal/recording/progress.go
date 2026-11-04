package recording

import (
	"math"

	"github.com/ericbutera/move/internal/activity"
)

// Progress uses bounded sensor evidence, not a physiological acceleration model.
const (
	MaxProgressInterval = 120.0
	MaxSupportedSpeed   = 45.0
	progressSpeedMargin = 2.0
	progressNoiseMeters = 5.0
)

type progressProjection struct {
	part      int
	meters    float64
	estimated bool
}

type distanceEstimate struct {
	meters *float64
	source string
}

func (progress *progressProjection) project(previous *ObservationFrame, frame ObservationFrame,
	continuous bool, result []SampleDecision,
) {
	status := "start"

	distance := distanceEstimate{}
	if previous != nil {
		distance, status = frameDistance(*previous, frame, continuous)
	}

	status = progress.advance(frame.Sample.Time != nil, distance, status)

	for index := frame.FirstSample; index < frame.EndSample; index++ {
		decision := &result[index]
		decision.ProgressPart, decision.ProgressEstimated = progress.part, progress.estimated

		decision.ProgressStatus = status
		if frame.Sample.Time != nil {
			decision.Progress = new(progress.meters)
		}
	}

	if distance.meters != nil && previous != nil {
		anchor := &result[frame.EndSample-1]
		anchor.DistanceDelta, anchor.DistanceSource = distance.meters, distance.source
		anchor.DistancePrevious = new(previous.EndSample - 1)
		anchor.MetricsContinuous = true
	}

	if frame.elevation >= 0 && result[frame.elevation].ElevationPrevious != nil {
		result[frame.elevation].MetricsContinuous = true
	}
}

func (progress *progressProjection) advance(timed bool, distance distanceEstimate, status string) string {
	if !timed {
		return "untimed"
	}

	switch status {
	case "gap", "untimed":
		progress.part++
		progress.meters, progress.estimated = 0, false

		return "gap"
	case "continuous", "estimated":
		if distance.meters != nil {
			progress.meters += *distance.meters
			progress.estimated = progress.estimated || distance.source == "speed-estimate"
		}
	}

	return status
}

func frameDistance(previous, current ObservationFrame, continuous bool) (distanceEstimate, string) {
	if current.Sample.Break || reversed(previous.Sample, current.Sample) {
		return distanceEstimate{}, "gap"
	}

	seconds := sampleInterval(&previous.Sample, &current.Sample)
	if seconds != nil && (*seconds <= 0 || *seconds >= MaxProgressInterval) {
		return distanceEstimate{}, "gap"
	}

	gps := gpsIncrement(previous.Sample, current.Sample, continuous)

	counter := counterIncrement(previous.Sample, current.Sample)
	if seconds == nil {
		if counter != nil {
			return distanceEstimate{counter, "counter"}, "untimed"
		}

		return distanceEstimate{gps, "gps"}, "untimed"
	}

	return supportedDistance(previous.Sample, current.Sample, *seconds, counter, gps)
}

func reversed(previous, current activity.Sample) bool {
	seconds := sampleInterval(&previous, &current)

	return seconds != nil && *seconds < 0
}

func gpsIncrement(previous, current activity.Sample, continuous bool) *float64 {
	if !continuous || !hasPosition(&previous) || !hasPosition(&current) {
		return nil
	}

	return new(haversine(previous, current))
}

func counterIncrement(previous, current activity.Sample) *float64 {
	if previous.Distance == nil || current.Distance == nil || *current.Distance < *previous.Distance {
		return nil
	}

	return Nonnegative(new(*current.Distance - *previous.Distance))
}

// SupportedSpeed excludes unsupported raw values from derived signals and displays.
func SupportedSpeed(speed *float64) *float64 {
	speed = Nonnegative(speed)
	if speed == nil || *speed > MaxSupportedSpeed {
		return nil
	}

	return speed
}

func supportedDistance(previous, current activity.Sample, seconds float64,
	counter, gps *float64,
) (distanceEstimate, string) {
	before, after := SupportedSpeed(previous.Speed), SupportedSpeed(current.Speed)

	limit := MaxSupportedSpeed * seconds
	if before != nil && after != nil {
		limit = math.Min(limit, progressSpeedMargin*math.Max(*before, *after)*seconds+progressNoiseMeters)
	}

	if counter != nil && *counter <= limit {
		return distanceEstimate{counter, "counter"}, "continuous"
	}

	if gps != nil && *gps <= limit {
		return distanceEstimate{gps, "gps"}, "continuous"
	}

	if before != nil && after != nil {
		estimate := (*before + *after) / 2 * seconds

		return distanceEstimate{new(estimate), "speed-estimate"}, "estimated"
	}

	return distanceEstimate{}, "gap"
}
