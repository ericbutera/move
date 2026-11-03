package recording

import (
	"time"

	"github.com/ericbutera/move/internal/activity"
)

const (
	ViewVersion    = 1
	MaxChartPoints = 2000
)

// DisplayPoints uses the first timed observation as its axis origin and skips
// non-increasing clocks. Every skipped discontinuity survives display reduction.
// It retains endpoints and evenly spaced source indexes; summaries own extrema.
func DisplayPoints(value activity.Recording, decisions []SampleDecision) ([]activity.ChartPoint, error) {
	if err := validateDecisions(value.Samples, decisions); err != nil {
		return nil, err
	}

	result := []activity.ChartPoint{}

	var origin, previous *time.Time

	pendingBreak := true
	stride := max(1, (len(value.Samples)+MaxChartPoints-2)/(MaxChartPoints-1))
	nextSelect := 0

	for first := 0; first < len(value.Samples); {
		frame := frameAt(value.Samples, first)
		index, sample := frame.end-1, frame.sample
		first = frame.end
		decision := decisions[index]

		pendingBreak = pendingBreak || sample.Break ||
			decision.ProgressStatus == "gap" || decision.ProgressStatus == "untimed"
		if sample.Time == nil || (previous != nil && !sample.Time.After(*previous)) {
			pendingBreak = true

			continue
		}

		previous = sample.Time
		if origin == nil {
			origin = sample.Time
		}

		if index < nextSelect && index != len(value.Samples)-1 {
			continue
		}

		nextSelect = index + stride
		result = append(result, activity.ChartPoint{
			SampleNo: index, ProgressPart: decision.ProgressPart, Estimated: decision.ProgressEstimated,
			ElapsedSeconds: sample.Time.Sub(*origin).Seconds(), DistanceM: decision.Progress,
			ElevationM: sample.Elevation, SpeedMPS: supportedSpeed(sample.Speed),
			HeartRateBPM: sample.HeartRate, CadenceRPM: sample.Cadence, PowerW: sample.Power, Break: pendingBreak,
		})
		pendingBreak = false
	}

	return result, nil
}
