package recording

import (
	"math"

	"github.com/ericbutera/move/internal/activity"
)

type sampleTotals struct {
	distance, ascent, descent float64
	hasDistance, hasElevation bool
}

// Offline decoding has no persisted decisions; classify its observations once.
func metricContinuity(value *activity.Recording) []bool {
	connected := make([]bool, len(value.Samples))

	var policy Continuity

	for index := range value.Samples {
		connected[index] = !value.Samples[index].Break

		if value.ContinuityVersion > 0 {
			connected[index] = policy.Next(&value.Samples[index]).MetricsContinuous
		}
	}

	return connected
}

func observationTotals(samples []activity.Sample, connected []bool) sampleTotals {
	var totals sampleTotals

	for index := 1; index < len(samples); index++ {
		if connected[index] {
			totals.include(samples[index-1], samples[index])
		}
	}

	return totals
}

func (totals *sampleTotals) include(previous, current activity.Sample) {
	if previous.Distance != nil && current.Distance != nil && *current.Distance >= *previous.Distance {
		totals.distance += *current.Distance - *previous.Distance
		totals.hasDistance = true
	} else if hasPosition(&previous) && hasPosition(&current) {
		totals.distance += haversine(previous, current)
		totals.hasDistance = true
	}

	if previous.Elevation != nil && current.Elevation != nil {
		delta := *current.Elevation - *previous.Elevation
		totals.ascent += math.Max(delta, 0)
		totals.descent += math.Max(-delta, 0)
		totals.hasElevation = true
	}
}
