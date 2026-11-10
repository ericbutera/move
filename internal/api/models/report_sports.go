package models

import (
	"slices"

	"github.com/ericbutera/move/internal/activity"
)

// SelectedSports intersects a report's population with the selected canonical types.
func (request ReportRequest) SelectedSports() []activity.Sport {
	result := activity.Sports()
	if len(request.Sports) > 0 {
		result = make([]activity.Sport, 0, len(request.Sports))
		for _, sport := range request.Sports {
			result = append(result, activity.Sport(sport))
		}
	}

	if request.Report == "cycling-activities" {
		result = slices.DeleteFunc(result, func(sport activity.Sport) bool { return !sport.IsCycling() })
	}

	return result
}
