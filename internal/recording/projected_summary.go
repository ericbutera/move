package recording

import "github.com/ericbutera/move/internal/activity"

// SummarizeProjected reads published distance increments and elevation predecessors.
// It does not reclassify source observations or rescale progress to a native total.
func SummarizeProjected(value *activity.Recording, decisions []SampleDecision) error {
	if err := validateDecisions(value.Samples, decisions); err != nil {
		return err
	}

	summarize(value, projectedTotals(value.Samples, decisions))

	return nil
}

func projectedTotals(samples []activity.Sample, decisions []SampleDecision) sampleTotals {
	var totals sampleTotals

	for index, decision := range decisions {
		if !decision.MetricsContinuous {
			continue
		}

		if decision.DistanceDelta != nil {
			totals.distance += *decision.DistanceDelta
			totals.hasDistance = true
		}

		if decision.ElevationPrevious != nil {
			previous, current := samples[*decision.ElevationPrevious], samples[index]
			previous.Distance, previous.Latitude, previous.Longitude = nil, nil, nil
			current.Distance, current.Latitude, current.Longitude = nil, nil, nil
			totals.include(previous, current)
		}
	}

	return totals
}

func validateDecisions(samples []activity.Sample, decisions []SampleDecision) error {
	if len(samples) != len(decisions) {
		return activity.ErrIncompleteRecording
	}

	for index, decision := range decisions {
		for _, previous := range []*int{decision.GPSPrevious, decision.DistancePrevious, decision.ElevationPrevious} {
			if previous != nil && (*previous < 0 || *previous >= index) {
				return activity.ErrIncompleteRecording
			}
		}

		if decision.DistanceDelta != nil &&
			(Nonnegative(decision.DistanceDelta) == nil || decision.DistancePrevious == nil) {
			return activity.ErrIncompleteRecording
		}

		if decision.Progress != nil && Nonnegative(decision.Progress) == nil {
			return activity.ErrIncompleteRecording
		}
	}

	return nil
}
