// Package workflowhistory reads bounded, namespace-scoped execution history from Temporal.
package workflowhistory

import (
	"strings"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

func literal(value string) string { return "'" + strings.ReplaceAll(value, "'", "''") + "'" }

func visibilityQuery(request models.WorkflowListRequest) string {
	clauses := []string{"TaskQueue IN ('activity-ingestion', 'archive-preparation', 'activity-previews')"}
	if !request.IncludeChildren {
		clauses = append(clauses, "WorkflowType IN ('upload.bulk', 'strava.backfill', 'strava.delivery', 'activities.reprocess-user', 'segments.regenerate', 'segments.regenerate-efforts')")
	}

	switch request.Category {
	case "bulk":
		clauses = append(clauses, "WorkflowType STARTS_WITH 'upload.bulk'")
	case "strava":
		clauses = append(clauses, "WorkflowType STARTS_WITH 'strava.'")
	case "segments":
		clauses = append(clauses, "WorkflowType IN ('segments.regenerate', 'segments.regenerate-efforts')")
	case "reprocess":
		clauses = append(clauses, "WorkflowType = 'activities.reprocess-user'")
	}

	clauses = append(clauses, exactFilters(request)...)

	return strings.Join(clauses, " AND ") + " ORDER BY StartTime DESC"
}

func exactFilters(request models.WorkflowListRequest) []string {
	values := map[string]string{
		"WorkflowId": request.WorkflowID, "ExecutionStatus": statusName(request.Status),
		"MoveProvider": request.Provider,
	}
	if request.UserID != uuid.Nil {
		values["MoveUserId"] = request.UserID.String()
	}

	// Keep query text stable: cursors are bound to its exact contents.
	clauses := []string{}

	for _, key := range []string{"WorkflowId", "ExecutionStatus", "MoveProvider", "MoveUserId"} {
		if value := values[key]; value != "" {
			clauses = append(clauses, key+" = "+literal(value))
		}
	}

	if request.StartedAfter != "" {
		clauses = append(clauses, "StartTime >= "+literal(request.StartedAfter))
	}

	if request.StartedBefore != "" {
		clauses = append(clauses, "StartTime <= "+literal(request.StartedBefore))
	}

	return clauses
}

func statusName(value string) string {
	return map[string]string{
		"running": "Running", "completed": "Completed", "failed": "Failed", "canceled": "Canceled",
		"terminated": "Terminated", "continued_as_new": "ContinuedAsNew", "timed_out": "TimedOut",
	}[value]
}

func Validate(request models.WorkflowListRequest, indexed bool) error {
	if (request.UserID != uuid.Nil || request.Provider != "") && !indexed {
		return models.ErrWorkflowFilter
	}

	if request.Category != "" && request.Category != "bulk" && request.Category != "strava" && request.Category != "reprocess" && request.Category != "segments" {
		return models.ErrWorkflowFilter
	}

	if request.Status != "" && statusName(request.Status) == "" {
		return models.ErrWorkflowFilter
	}

	if request.Provider != "" && request.Provider != "strava" && request.Provider != "garmin" {
		return models.ErrWorkflowFilter
	}

	return validateDates(request)
}

func validateDates(request models.WorkflowListRequest) error {
	var after, before time.Time

	var err error

	if request.StartedAfter != "" {
		after, err = time.Parse(time.RFC3339Nano, request.StartedAfter)
		if err != nil {
			return models.ErrWorkflowFilter
		}
	}

	if request.StartedBefore != "" {
		before, err = time.Parse(time.RFC3339Nano, request.StartedBefore)
		if err != nil {
			return models.ErrWorkflowFilter
		}
	}

	if !after.IsZero() && !before.IsZero() && after.After(before) {
		return models.ErrWorkflowFilter
	}

	return nil
}
