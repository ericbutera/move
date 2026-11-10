package workflowhistory

import (
	"net/url"
	"strings"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
	"go.temporal.io/api/common/v1"
	"go.temporal.io/api/workflow/v1"
	"go.temporal.io/sdk/converter"
)

func (repository *Repository) record(info *workflow.WorkflowExecutionInfo) models.WorkflowRun {
	end := time.Now()

	result := models.WorkflowRun{
		WorkflowID: info.GetExecution().GetWorkflowId(), RunID: info.GetExecution().GetRunId(),
		Namespace: repository.settings.Namespace, Type: info.GetType().GetName(),
		Category: category(info.GetType().GetName()), Status: status(info.GetStatus().String()),
		StartedAt: info.GetStartTime().AsTime(), Parent: reference(info.GetParentExecution()),
	}
	if info.GetCloseTime() != nil {
		end = info.GetCloseTime().AsTime()
		result.ClosedAt = &end
	}

	result.DurationSeconds = max(0, int64(end.Sub(result.StartedAt).Seconds()))
	result.TemporalURL = repository.runURL(result.WorkflowReference)
	result.UserID = ownerID(payloadString(info.GetMemo().GetFields()["MoveUserId"]))

	result.Provider = payloadString(info.GetMemo().GetFields()["MoveProvider"])
	if result.UserID == "" {
		historicalOwner(&result)
	}

	return result
}

func status(value string) string {
	return map[string]string{
		"Running": "running", "Completed": "completed", "Failed": "failed", "Canceled": "canceled",
		"Terminated": "terminated", "ContinuedAsNew": "continued_as_new", "TimedOut": "timed_out",
	}[value]
}

func category(name string) string {
	switch {
	case strings.HasPrefix(name, "upload.bulk"):
		return "bulk"
	case strings.HasPrefix(name, "strava."):
		return "strava"
	case name == "segments.regenerate" || name == "segments.regenerate-efforts":
		return "segments"
	case name == "activities.reprocess-user":
		return "reprocess"
	default:
		return "activity"
	}
}

func payloadString(payload *common.Payload) string {
	if payload == nil {
		return ""
	}

	var value string
	if err := converter.GetDefaultDataConverter().FromPayload(payload, &value); err != nil {
		return ""
	}

	return value
}

func historicalOwner(result *models.WorkflowRun) {
	if suffix, ok := strings.CutPrefix(result.WorkflowID, "activities-reprocess:"); ok {
		result.UserID = ownerID(suffix)
	}

	if suffix, ok := strings.CutPrefix(result.WorkflowID, "upload.bulk."); ok {
		owner, archive, _ := strings.Cut(suffix, ".")
		result.UserID = ownerID(owner)
		result.Provider, _, _ = strings.Cut(archive, "-")
	}
}

func reference(execution *common.WorkflowExecution) *models.WorkflowReference {
	if execution == nil {
		return nil
	}

	return &models.WorkflowReference{WorkflowID: execution.GetWorkflowId(), RunID: execution.GetRunId()}
}

func (repository *Repository) runURL(run models.WorkflowReference) string {
	if repository.settings.UIURL == "" {
		return ""
	}

	return strings.TrimRight(repository.settings.UIURL, "/") + "/namespaces/" + url.PathEscape(repository.settings.Namespace) +
		"/workflows/" + url.PathEscape(run.WorkflowID) + "/" + url.PathEscape(run.RunID) + "/history"
}

func ownerID(value string) string {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return ""
	}

	return id.String()
}
