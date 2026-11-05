package recording

import (
	"iter"

	"github.com/ericbutera/move/internal/activity"
)

// WindowObservationFrames visits only frames overlapping inclusive source bounds.
// Complete endpoint frames retain supplemental sensors outside the GPS window.
// Source indexes and explicit breaks are identical to the whole-recording iterator.
func WindowObservationFrames(samples []activity.Sample, bounds [2]int) (iter.Seq[ObservationFrame], error) {
	if !validWindowBounds(len(samples), bounds) {
		return nil, activity.ErrIncompleteRecording
	}

	first := bounds[0]
	for first > 0 && !samples[first].Break && sameInstant(samples[first-1], samples[first]) {
		first--
	}

	return observationFrames(samples, first, bounds[1]), nil
}

func validWindowBounds(count int, bounds [2]int) bool {
	return bounds[0] >= 0 && bounds[1] >= bounds[0] && bounds[1] < count
}
