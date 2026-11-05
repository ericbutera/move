package recording

import "github.com/ericbutera/move/internal/activity"

// SpeedMPS prefers supplied speed, then uses this frame's saved incoming distance interval.
// It never changes source observations or infers speed through a missing or broken interval.
func (frame ObservationFrame) SpeedMPS(samples []activity.Sample, decisions []SampleDecision) *float64 {
	if speed := SupportedSpeed(frame.Sample.Speed); speed != nil {
		return speed
	}

	if len(samples) != len(decisions) || frame.EndSample <= 0 || frame.EndSample > len(decisions) {
		return nil
	}

	interval := decisions[frame.EndSample-1]
	if !interval.MetricsContinuous || interval.DistancePrevious == nil ||
		(interval.DistanceSource != "gps" && interval.DistanceSource != "counter") {
		return nil
	}

	previous := *interval.DistancePrevious
	if previous < 0 || previous >= frame.FirstSample {
		return nil
	}

	seconds := sampleInterval(&samples[previous], &frame.Sample)
	if seconds == nil || *seconds <= 0 || *seconds >= MaxProgressInterval {
		return nil
	}

	return SupportedSpeed(SpeedFromDistance(interval.DistanceDelta, seconds))
}

func summarizeProjectedSignals(value *activity.Recording, decisions []SampleDecision) {
	SummarizeSignals(value)

	metrics := &value.Summary.Metrics
	if metrics.MaxSpeed != nil {
		return
	}

	var maximum *float64

	for frame := range ObservationFrames(value.Samples) {
		speed := frame.SpeedMPS(value.Samples, decisions)
		if speed != nil && (maximum == nil || *speed > *maximum) {
			maximum = speed
		}
	}

	SetMetric(&metrics.MaxSpeed, maximum, "max_speed", "interval-max-plausible-speed", metrics)
}
