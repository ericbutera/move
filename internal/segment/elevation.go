package segment

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
)

// MeasureElevation enriches matched windows from full saved observations.
// Display points and definition heights never stand in for the ridden effort.
func MeasureElevation(samples []activity.Sample, decisions []recording.SampleDecision, efforts []Effort) error {
	for index := range efforts {
		effort := &efforts[index]

		elevation, err := recording.ElevationWindow(samples, decisions, [2]int{effort.FirstSample, effort.LastSample})
		if err != nil {
			return err
		}

		effort.AscentM, effort.AverageGradePercent = nil, nil
		if elevation.Complete {
			effort.AscentM = new(elevation.AscentM)
			effort.AverageGradePercent = elevation.AverageGradePercent(effort.DistanceMeters)
		}
	}

	return nil
}
