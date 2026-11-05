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

		peak, err := windowHeartRate(samples, effort.FirstSample, effort.LastSample)
		if err != nil {
			return err
		}

		effort.MaxHeartRateBPM = peak
	}

	return nil
}

func windowHeartRate(samples []activity.Sample, first, last int) (*float64, error) {
	var peak *float64

	frames, err := recording.WindowObservationFrames(samples, [2]int{first, last})
	if err != nil {
		return nil, err
	}

	for frame := range frames {
		value := recording.Nonnegative(frame.Sample.HeartRate)
		if value != nil && (peak == nil || *value > *peak) {
			peak = value
		}
	}

	return peak, nil
}
