package recording

import (
	"math"

	"github.com/ericbutera/move/internal/activity"
)

// ContinuityVersion identifies source-time groups and saved plausible progress with Bike GPS thresholds.
const ContinuityVersion = 2

// ContinuityStep is a saved derived decision; it never changes a source observation.
type ContinuityStep struct {
	PartNo            int
	GPSAccepted       bool
	GPSConnected      bool
	MetricsContinuous bool
	Reason            string
}

// Continuity walks observations in source order. Its zero value starts a new path.
type Continuity struct {
	previous *activity.Sample
	part     int
	started  bool
}

// Next classifies one source observation and advances the shared path state.
func (policy *Continuity) Next(current *activity.Sample) ContinuityStep {
	step := continuityEdge(policy.previous, current)

	if policy.started && !step.GPSConnected {
		policy.part++
	}

	policy.started = true

	step.PartNo = policy.part

	policy.previous = current

	if step.Reason == "speed" {
		// Resume at the next observation, never draw a new edge from a suspect endpoint.
		policy.previous = nil
	}

	return step
}

func continuityEdge(previous, current *activity.Sample) ContinuityStep {
	step := ContinuityStep{GPSAccepted: hasPosition(current), Reason: "start"}

	if previous == nil {
		return step
	}

	if current.Break {
		step.Reason = "source-break"

		return step
	}

	seconds := sampleInterval(previous, current)

	if seconds != nil && *seconds < 0 {
		step.Reason = "time-reversal"

		return step
	}

	step.MetricsContinuous = true

	if !step.GPSAccepted || !hasPosition(previous) {
		step.Reason = "missing-gps"

		return step
	}

	if reason := gpsBreak(haversine(*previous, *current), seconds); reason != "" {
		step.Reason, step.MetricsContinuous = reason, false

		step.GPSAccepted = reason != "speed"

		return step
	}

	if math.Abs(*current.Longitude-*previous.Longitude) > 180 {
		step.Reason, step.MetricsContinuous = "antimeridian", false

		return step
	}

	step.GPSConnected, step.Reason = true, "continuous"

	return step
}

func sampleInterval(previous, current *activity.Sample) *float64 {
	if previous.Time == nil || current.Time == nil {
		return nil
	}

	return new(current.Time.Sub(*previous.Time).Seconds())
}

func hasPosition(sample *activity.Sample) bool {
	latitude, longitude := Coordinate(sample.Latitude, sample.Longitude)

	return latitude != nil && longitude != nil
}

func gpsBreak(meters float64, seconds *float64) string {
	if seconds != nil && meters/math.Max(*seconds, 1) > MaxSupportedSpeed {
		return "speed"
	}

	if meters > 5000 {
		return "distance"
	}

	if seconds != nil && *seconds >= 120 && meters > 200 {
		return "time-gap"
	}

	return ""
}
