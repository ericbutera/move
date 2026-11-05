package fit

import "github.com/ericbutera/move/internal/activity"

func (result *builder) multisessionSummary() {
	first := result.Sessions[0]
	summary := &result.Summary
	summary.StartedAt, summary.EndedAt = first.StartedAt, first.EndedAt
	summary.Context, summary.Assisted = first.Context, first.Assisted

	result.Timing = &activity.Timing{StartSource: "fit-sessions", EndSource: "fit-sessions-elapsed"}
	for _, session := range result.Sessions {
		if session.NormalizedSport != first.NormalizedSport {
			summary.Sport = activity.SportMultisport
		}

		if session.EndedAt.After(*summary.EndedAt) {
			summary.EndedAt = session.EndedAt
		}

		summary.Context.Indoor = commonBool(summary.Context.Indoor, session.Context.Indoor)
		summary.Context.Virtual = commonBool(summary.Context.Virtual, session.Context.Virtual)
		summary.Context.Outdoor = commonBool(summary.Context.Outdoor, session.Context.Outdoor)
		summary.Assisted = commonBool(summary.Assisted, session.Assisted)
		result.Timing.BoundsConflict = result.Timing.BoundsConflict || session.BoundsConflict
	}

	if summary.Sport == activity.SportMultisport {
		result.TypeFields = activity.TypeFields{Vocabulary: activity.FormatFIT, Sport: "multisport"}
	}
}

func commonBool(left, right *bool) *bool {
	if left == nil || right == nil || *left != *right {
		return nil
	}

	return left
}
