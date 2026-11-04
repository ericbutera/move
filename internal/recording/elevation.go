package recording

import "github.com/ericbutera/move/internal/activity"

// ElevationTotals contains uncorrected deltas from complete saved height coverage.
type ElevationTotals struct {
	AscentM, DescentM float64
	Complete          bool
}

// AverageGradePercent is net rise over traversal distance, not accumulated ascent.
func (totals ElevationTotals) AverageGradePercent(distanceMeters float64) *float64 {
	if !totals.Complete {
		return nil
	}

	return AverageGradePercent(totals.AscentM-totals.DescentM, distanceMeters)
}

// ElevationWindow includes the complete timestamp frames at both source bounds.
// A missing height or saved edge makes the whole window unavailable. It never
// bridges gaps, smooths source heights, or includes the edge entering the window.
func ElevationWindow(samples []activity.Sample, decisions []SampleDecision, bounds [2]int) (ElevationTotals, error) {
	if err := ValidateWindow(samples, decisions, bounds); err != nil {
		return ElevationTotals{}, err
	}

	var totals sampleTotals

	var previous *ObservationFrame

	for frame := range ObservationFrames(samples) {
		if frame.FirstSample > bounds[1] {
			break
		}

		if frame.EndSample <= bounds[0] {
			continue
		}

		if Number(frame.Sample.Elevation) == nil {
			return ElevationTotals{}, nil
		}

		if previous != nil {
			if !connectedHeight(*previous, decisions[frame.elevation]) {
				return ElevationTotals{}, nil
			}

			totals.include(previous.Sample, frame.Sample)
		}

		previous = &frame
	}

	if !totals.hasElevation {
		return ElevationTotals{}, nil
	}

	return ElevationTotals{AscentM: totals.ascent, DescentM: totals.descent, Complete: true}, nil
}

func connectedHeight(previous ObservationFrame, edge SampleDecision) bool {
	return edge.MetricsContinuous && edge.ElevationPrevious != nil && *edge.ElevationPrevious == previous.elevation
}

// AverageGradePercent shares net-rise geometry across effort and climb measurements.
func AverageGradePercent(netRiseM, distanceM float64) *float64 {
	if Number(&netRiseM) == nil || Nonnegative(&distanceM) == nil || distanceM == 0 {
		return nil
	}

	return Number(new(100 * (netRiseM / distanceM)))
}
