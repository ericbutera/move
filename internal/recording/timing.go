package recording

import (
	"time"

	"github.com/ericbutera/move/internal/activity"
)

// SampleTimeBounds finds observed extrema without changing source order or continuity.
func SampleTimeBounds(samples []activity.Sample) (earliest, latest *time.Time) {
	for _, sample := range samples {
		if sample.Time == nil {
			continue
		}

		if earliest == nil || sample.Time.Before(*earliest) {
			earliest = sample.Time
		}

		if latest == nil || sample.Time.After(*latest) {
			latest = sample.Time
		}
	}

	return earliest, latest
}
