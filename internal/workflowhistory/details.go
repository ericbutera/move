package workflowhistory

import (
	"context"
	"slices"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"go.temporal.io/api/workflowservice/v1"
)

func (repository *Repository) describe(ctx context.Context, request models.WorkflowRunRequest) (*workflowservice.DescribeWorkflowExecutionResponse, error) {
	description, err := repository.connection.DescribeWorkflowExecution(ctx, request.WorkflowID, request.RunID.String())
	if err != nil {
		return nil, readError(err)
	}

	info := description.GetWorkflowExecutionInfo()

	queue := info.GetTaskQueue()
	if queue == "" {
		queue = description.GetExecutionConfig().GetTaskQueue().GetName()
	}

	if !slices.Contains([]string{"activity-ingestion", "archive-preparation", "activity-previews"}, queue) {
		return nil, models.ErrWorkflowNotFound
	}

	return description, nil
}

func (repository *Repository) Details(ctx context.Context, request models.WorkflowRunRequest) (models.WorkflowDetails, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	description, err := repository.describe(ctx, request)
	if err != nil {
		return models.WorkflowDetails{}, err
	}

	result := models.WorkflowDetails{
		WorkflowRun:   repository.record(description.GetWorkflowExecutionInfo()),
		HistoryLength: description.GetWorkflowExecutionInfo().GetHistoryLength(), PendingChildren: []models.WorkflowReference{},
	}
	for _, child := range description.GetPendingChildren() {
		result.PendingChildren = append(result.PendingChildren, models.WorkflowReference{WorkflowID: child.GetWorkflowId(), RunID: child.GetRunId()})
	}

	progress, available, err := repository.progress(ctx, description)
	if available {
		result.Progress = &progress
	}

	return result, err
}
