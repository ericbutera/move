package recording

import (
	"math"

	"github.com/ericbutera/move/internal/activity"
)

type sampleTotals struct {
	distance, ascent, descent float64
	hasDistance, hasElevation bool
}

func (totals *sampleTotals) include(previous, current activity.Sample) {
	if previous.Elevation != nil && current.Elevation != nil {
		delta := *current.Elevation - *previous.Elevation
		totals.ascent += math.Max(delta, 0)
		totals.descent += math.Max(-delta, 0)
		totals.hasElevation = true
	}
}
