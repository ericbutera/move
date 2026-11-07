package workflowhistory

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/pagination"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/api/workflowservice/v1"
	"go.temporal.io/sdk/client"
)

type Settings struct {
	Namespace string
	UIURL     string
	Indexed   bool
}

type Repository struct {
	connection client.Client
	settings   Settings
}

func New(connection client.Client, settings Settings) *Repository {
	return &Repository{connection: connection, settings: settings}
}

func (repository *Repository) List(ctx context.Context, request models.WorkflowListRequest) (models.WorkflowPage, error) {
	query := visibilityQuery(request)
	scope := fmt.Sprintf("%s:%d:%s", repository.settings.Namespace, request.PerPage, query)

	token, err := pagination.DecodeContinuation(request.Cursor, scope, request.Page)
	if err != nil {
		return models.WorkflowPage{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	response, err := repository.connection.ListWorkflow(ctx, &workflowservice.ListWorkflowExecutionsRequest{
		Namespace: repository.settings.Namespace, PageSize: int32(request.PerPage), Query: query, NextPageToken: token,
	})
	if err != nil {
		return models.WorkflowPage{}, readError(err)
	}

	next, err := pagination.EncodeContinuation(response.GetNextPageToken(), scope, request.Page+1)
	if err != nil {
		return models.WorkflowPage{}, err
	}

	result := models.WorkflowPage{
		Executions: make([]models.WorkflowRun, 0, len(response.GetExecutions())),
		Page:       request.Page, PerPage: request.PerPage, NextCursor: next, OwnerFiltersAvailable: repository.settings.Indexed,
	}
	for _, execution := range response.GetExecutions() {
		result.Executions = append(result.Executions, repository.record(execution))
	}

	return result, nil
}

func readError(err error) error {
	if errors.Is(err, context.Canceled) {
		return err
	}

	if _, ok := errors.AsType[*serviceerror.NotFound](err); ok {
		return models.ErrWorkflowNotFound
	}

	if _, ok := errors.AsType[*serviceerror.InvalidArgument](err); ok {
		return models.ErrWorkflowFilter
	}

	return fmt.Errorf("%w: %w", models.ErrWorkflowUnavailable, err)
}
