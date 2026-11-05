package recording

import "github.com/ericbutera/move/internal/activity"

type ZoneAnalysis struct {
	Recording ZoneDistribution
	Sessions  []ZoneDistribution
}

// AnalyzeHeartRateZones shares full frames and thresholds while keeping each native leg separate.
func AnalyzeHeartRateZones(value activity.Recording, ceilings []int) (ZoneAnalysis, error) {
	whole, err := HeartRateZones(value.Samples, ceilings)

	result := ZoneAnalysis{Recording: whole}
	if err != nil || len(value.Sessions) < 2 {
		return result, err
	}

	result.Sessions = make([]ZoneDistribution, len(value.Sessions))
	for index, session := range value.Sessions {
		if session.BoundsConflict {
			continue
		}

		if session.FirstSample < 0 || session.FirstSample > len(value.Samples) || session.SampleCount < 0 || session.SampleCount > len(value.Samples)-session.FirstSample {
			return result, activity.ErrIncompleteRecording
		}

		result.Sessions[index], err = HeartRateZones(value.Samples[session.FirstSample:session.FirstSample+session.SampleCount], ceilings)
		if err != nil {
			return result, err
		}
	}

	return result, nil
}
