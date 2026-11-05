package recording

import "github.com/ericbutera/move/internal/activity"

// SupportedSamples selects physical legs using saved classification. An explicit parent sport edit
// applies to the whole recording; otherwise each native leg retains its own sport/context.
func SupportedSamples(value activity.Recording, selected activity.Sport, supports func(activity.Sport) bool) []bool {
	result := make([]bool, len(value.Samples))
	parent := value.Summary

	parent.Sport = selected
	if len(value.Sessions) < 2 || selected != value.Summary.Sport {
		for i := range result {
			result[i] = physicalSummary(parent, supports)
		}

		return result
	}

	if !physicalContext(parent.Context) {
		return result
	}

	for _, session := range value.Sessions {
		allowed := physicalSummary(session.Summary(), supports)
		for i := session.FirstSample; i < session.FirstSample+session.SampleCount; i++ {
			result[i] = allowed
		}
	}

	return result
}

func physicalSummary(summary activity.Summary, supports func(activity.Sport) bool) bool {
	return supports(summary.Sport) && physicalContext(summary.Context)
}

func physicalContext(context activity.Context) bool {
	return (context.Indoor == nil || !*context.Indoor) && (context.Virtual == nil || !*context.Virtual)
}

// SupportedClimbDecisions keeps the saved full-input indexes while excluding unsupported legs.
func SupportedClimbDecisions(value activity.Recording, selected activity.Sport,
	decisions []SampleDecision,
) []SampleDecision {
	allowed := SupportedSamples(value, selected, activity.Sport.SupportsClimbs)

	result := append([]SampleDecision(nil), decisions...)
	for i := range result {
		if !allowed[i] {
			result[i].Progress = nil
		}
	}

	return result
}
