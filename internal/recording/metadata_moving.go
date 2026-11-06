package recording

import (
	"math"

	"github.com/ericbutera/move/internal/activity"
)

// FIT native declarations have centimetre/millisecond resolution. Garmin's export
// keeps floating conversion residue and may also contain user-trimmed summaries.
const (
	garminDistanceResolutionMeters = 0.01
	garminElapsedResolutionSeconds = 0.001
)

func linkedMovingSeconds(summary activity.Summary, metadata activity.SourceMetadata) *float64 {
	moving := Nonnegative(metadata.MovingSeconds)

	if metadata.Provider != activity.ProviderGarmin {
		return moving
	}

	if moving == nil || summary.StartedAt == nil || metadata.StartedAt == nil ||
		!summary.StartedAt.Equal(*metadata.StartedAt) ||
		!sameNativeMetric(summary.Metrics.Distance, metadata.DistanceMeters, garminDistanceResolutionMeters) ||
		!sameNativeMetric(summary.Metrics.Elapsed, metadata.ElapsedSeconds, garminElapsedResolutionSeconds) {
		return nil
	}

	if *moving > *summary.Metrics.Elapsed+garminElapsedResolutionSeconds {
		return nil
	}

	return moving
}

func sameNativeMetric(native, provider *float64, resolution float64) bool {
	return native != nil && provider != nil && math.Abs(*native-*provider) <= resolution
}
