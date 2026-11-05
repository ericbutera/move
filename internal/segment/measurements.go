package segment

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
)

// MeasureEfforts uses full observations before effort playback is reduced.
func MeasureEfforts(samples []activity.Sample, decisions []recording.SampleDecision, efforts []Effort) error {
	if err := MeasureElevation(samples, decisions, efforts); err != nil {
		return err
	}

	for index := range efforts {
		effort := &efforts[index]
		effort.MaxHeartRateBPM = windowHeartRate(samples, effort.FirstSample, effort.LastSample)
	}

	return nil
}

func windowHeartRate(samples []activity.Sample, first, last int) *float64 {
	var peak *float64

	for frame := range recording.ObservationFrames(samples) {
		if frame.FirstSample > last {
			break
		}

		if frame.EndSample <= first {
			continue
		}

		value := recording.Nonnegative(frame.Sample.HeartRate)
		if value != nil && (peak == nil || *value > *peak) {
			peak = value
		}
	}

	return peak
}
