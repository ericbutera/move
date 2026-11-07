package workflowhistory

import (
	"context"
	"fmt"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/pagination"
	"go.temporal.io/api/common/v1"
	"go.temporal.io/api/workflowservice/v1"
)

func (repository *Repository) History(ctx context.Context, request models.WorkflowHistoryRequest) (models.WorkflowHistoryPage, error) {
	scope := fmt.Sprintf("history:%s:%s:%s:%d", repository.settings.Namespace, request.WorkflowID, request.RunID, request.PerPage)

	token, err := pagination.DecodeContinuation(request.Cursor, scope, request.Page)
	if err != nil {
		return models.WorkflowHistoryPage{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if _, err := repository.describe(ctx, request.WorkflowRunRequest); err != nil {
		return models.WorkflowHistoryPage{}, err
	}

	response, err := repository.connection.WorkflowService().GetWorkflowExecutionHistory(ctx, &workflowservice.GetWorkflowExecutionHistoryRequest{
		Namespace:       repository.settings.Namespace,
		Execution:       &common.WorkflowExecution{WorkflowId: request.WorkflowID, RunId: request.RunID.String()},
		MaximumPageSize: int32(request.PerPage), NextPageToken: token,
	})
	if err != nil {
		return models.WorkflowHistoryPage{}, readError(err)
	}

	next, err := pagination.EncodeContinuation(response.GetNextPageToken(), scope, request.Page+1)
	if err != nil {
		return models.WorkflowHistoryPage{}, err
	}

	result := models.WorkflowHistoryPage{Page: request.Page, PerPage: request.PerPage, NextCursor: next, Events: []models.WorkflowEvent{}}

	for _, event := range response.GetHistory().GetEvents() {
		entry := models.WorkflowEvent{ID: event.GetEventId(), Type: event.GetEventType().String(), Time: event.GetEventTime().AsTime()}
		if child := event.GetChildWorkflowExecutionStartedEventAttributes(); child != nil {
			entry.Child = reference(child.GetWorkflowExecution())
		}

		result.Events = append(result.Events, entry)
	}

	return result, nil
}
