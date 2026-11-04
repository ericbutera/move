package segment

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
)

// Observations adapts saved normalization decisions without classifying the route again.
// Estimation applies to the incoming interval, not the cumulative part before a window.
func Observations(samples []activity.Sample, decisions []recording.SampleDecision) ([]Observation, error) {
	if len(samples) != len(decisions) {
		return nil, activity.ErrIncompleteRecording
	}

	result := []Observation{}

	for index, sample := range samples {
		decision := decisions[index]
		if !decision.GPSAccepted || sample.Latitude == nil || sample.Longitude == nil {
			continue
		}

		result = append(result, observationAt(sample, decision, index))
	}

	return result, nil
}

func observationAt(sample activity.Sample, decision recording.SampleDecision, index int) Observation {
	return Observation{
		Latitude: *sample.Latitude, Longitude: *sample.Longitude, Elevation: sample.Elevation,
		Sample: index, Part: decision.PartNo, ProgressPart: decision.ProgressPart,
		PreviousSample: decision.GPSPrevious, Time: sample.Time, Progress: decision.Progress,
		Estimated: decision.ProgressStatus == "estimated",
	}
}
