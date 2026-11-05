package fitness

import "github.com/ericbutera/move/internal/activity"

// EstimateSessions sums cycling legs once into the parent activity's existing daily fact.
// A run/swim/transition cannot contribute duration or heart-rate intensity to cycling load.
func EstimateSessions(saved activity.Saved, sessions []activity.Session) *Load {
	return EstimateSessionZones(saved, sessions, nil)
}

// EstimateSessionZones uses each cycling leg's own distribution, excluding other sports.
func EstimateSessionZones(saved activity.Saved, sessions []activity.Session, zones map[int][]activity.HeartRateZone) *Load {
	if len(sessions) < 2 {
		return EstimateWithZones(saved, zones[activity.WholeRecordingZones])
	}

	if saved.StartedAt == nil {
		return nil
	}

	var result *Load

	for index, session := range sessions {
		load := EstimateWithZones(activity.Saved{Summary: session.Summary()}, zones[index])
		if load == nil {
			continue
		}

		if result == nil {
			result = &Load{Day: UTCDate(*saved.StartedAt), Method: load.Method}
		}

		result.Value += load.Value
		result.Method = combinedEstimateMethod(result.Method, load.Method)
	}

	return result
}

// Keep the least certain contributing method visible in the existing load contract.
func combinedEstimateMethod(left, right string) string {
	if left == MethodDurationAssumption || right == MethodDurationAssumption {
		return MethodDurationAssumption
	}

	if left == MethodHeartRateDefaultMaximum || right == MethodHeartRateDefaultMaximum {
		return MethodHeartRateDefaultMaximum
	}

	if left == MethodHeartRateZones && right == MethodHeartRateZones {
		return MethodHeartRateZones
	}

	return MethodHeartRateRatio
}
