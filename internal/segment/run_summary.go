package segment

import "math"

const (
	TrendFaster         = "faster"
	TrendSlower         = "slower"
	TrendSteady         = "steady"
	trendMinimumSeconds = 8.0
	trendFraction       = 0.03
)

// RunSummary describes every traversal of one definition within one recording.
// It is calculated before paging or display-point reduction.
type RunSummary struct {
	BestIndex        *int
	PeakHeartRateBPM *float64
	Trend            *string
}

func SummarizeRuns(efforts []Effort) RunSummary {
	result := RunSummary{}
	for index, effort := range efforts {
		if effort.DurationSeconds != nil && (result.BestIndex == nil ||
			*effort.DurationSeconds < *efforts[*result.BestIndex].DurationSeconds) {
			result.BestIndex = new(index)
		}

		if effort.MaxHeartRateBPM != nil && (result.PeakHeartRateBPM == nil ||
			*effort.MaxHeartRateBPM > *result.PeakHeartRateBPM) {
			result.PeakHeartRateBPM = effort.MaxHeartRateBPM
		}
	}

	if len(efforts) > 1 {
		result.Trend = runTrend(efforts[0].DurationSeconds, efforts[len(efforts)-1].DurationSeconds)
	}

	return result
}

func runTrend(first, last *float64) *string {
	if first == nil || last == nil {
		return nil
	}

	delta := *last - *first

	threshold := math.Max(trendMinimumSeconds, math.Round(*first*trendFraction))
	if delta <= -threshold {
		return new(TrendFaster)
	}

	if delta >= threshold {
		return new(TrendSlower)
	}

	return new(TrendSteady)
}
