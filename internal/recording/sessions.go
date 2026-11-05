package recording

import "github.com/ericbutera/move/internal/activity"

// ValidateSessions requires complete disjoint ownership in source order when sessions exist.
// Formats without explicit sessions keep their existing parent-owned observations.
func ValidateSessions(value activity.Recording) error {
	if len(value.Sessions) == 0 {
		return nil
	}

	if len(value.Sessions) > activity.MaxSessions {
		return Invalid("too many sessions")
	}

	samples, laps, events := 0, 0, 0
	for _, session := range value.Sessions {
		if !sessionRange(session.FirstSample, session.SampleCount, samples, len(value.Samples)) ||
			!sessionRange(session.FirstLap, session.LapCount, laps, len(value.Laps)) ||
			!sessionRange(session.FirstEvent, session.EventCount, events, len(value.Events)) {
			return Invalid("session row ranges must be complete and disjoint")
		}

		samples += session.SampleCount
		laps += session.LapCount
		events += session.EventCount
	}

	if samples != len(value.Samples) || laps != len(value.Laps) || events != len(value.Events) {
		return Invalid("session row ranges leave unowned observations")
	}

	return nil
}

func sessionRange(first, count, expected, total int) bool {
	return first == expected && count >= 0 && count <= total-first
}
