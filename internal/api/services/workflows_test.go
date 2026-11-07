package services_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type workflowRepository struct {
	request models.WorkflowListRequest
	run     models.WorkflowRun
}

func (repository *workflowRepository) List(_ context.Context, request models.WorkflowListRequest) (models.WorkflowPage, error) {
	repository.request = request

	return models.WorkflowPage{Executions: []models.WorkflowRun{repository.run}}, nil
}

func (repository *workflowRepository) Details(context.Context, models.WorkflowRunRequest) (models.WorkflowDetails, error) {
	return models.WorkflowDetails{WorkflowRun: repository.run}, nil
}

func (repository *workflowRepository) History(_ context.Context, request models.WorkflowHistoryRequest) (models.WorkflowHistoryPage, error) {
	return models.WorkflowHistoryPage{Page: request.Page, PerPage: request.PerPage}, nil
}

type workflowUsers struct{ ids []uuid.UUID }

func (users *workflowUsers) WorkflowUserNames(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	users.ids = ids

	return map[uuid.UUID]string{ids[0]: "Rider"}, nil
}

func TestWorkflowServicePreparesSharedPagingAndBatchesUserNames(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	repository := &workflowRepository{run: models.WorkflowRun{UserID: owner.String()}}
	users := &workflowUsers{}
	service := services.NewWorkflowRuns(repository, users, false)
	result, err := service.List(t.Context(), models.WorkflowListRequest{})
	require.NoError(t, err)
	require.Equal(t, 20, repository.request.PerPage)
	require.Equal(t, 1, repository.request.Page)
	require.Equal(t, []uuid.UUID{owner}, users.ids)
	require.Equal(t, "Rider", result.Executions[0].UserName)

	details, err := service.Details(t.Context(), models.WorkflowRunRequest{WorkflowID: "test", RunID: uuid.New()})
	require.NoError(t, err)
	require.Equal(t, "Rider", details.UserName)

	history, err := service.History(t.Context(), models.WorkflowHistoryRequest{})
	require.NoError(t, err)
	require.Equal(t, 1, history.Page)
	require.Equal(t, 20, history.PerPage)

	_, err = service.List(t.Context(), models.WorkflowListRequest{UserID: owner})
	require.ErrorIs(t, err, models.ErrWorkflowFilter)
}
