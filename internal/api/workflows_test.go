package api_test

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type workflowService struct {
	failure error
	request *models.WorkflowRunRequest
}

func (service workflowService) List(context.Context, models.WorkflowListRequest) (models.WorkflowPage, error) {
	return models.WorkflowPage{Page: 1, PerPage: 20, Executions: []models.WorkflowRun{}}, service.failure
}

func (service workflowService) Details(_ context.Context, request models.WorkflowRunRequest) (models.WorkflowDetails, error) {
	if service.request != nil {
		*service.request = request
	}

	return models.WorkflowDetails{WorkflowID: "workflow"}, service.failure
}

func (service workflowService) History(context.Context, models.WorkflowHistoryRequest) (models.WorkflowHistoryPage, error) {
	return models.WorkflowHistoryPage{Page: 1, PerPage: 20, Events: []models.WorkflowEvent{}}, service.failure
}

func TestWorkflowRoutesRequireActiveAdministrator(t *testing.T) {
	t.Parallel()

	for _, access := range []string{"anonymous", "user", "disabled", "admin"} {
		t.Run(access, func(t *testing.T) {
			t.Parallel()

			credentials := adminAuthentication{owner: uuid.New(), administrator: access == "admin", disabled: access == "disabled"}
			server := api.NewServer(api.Options{Auth: auth.NewService(credentials, credentials), WorkflowRuns: workflowService{}})
			token := "fixture"
			expected := http.StatusForbidden

			if access == "anonymous" {
				token = ""
				expected = http.StatusUnauthorized
			}

			if access == "admin" {
				expected = http.StatusOK
			}

			run := "/workflows/workflow/runs/" + uuid.NewString()
			for _, path := range []string{"/workflows", run, run + "/history"} {
				response := adminRequest(t, server, http.MethodGet, path, "", token)
				require.Equal(t, expected, response.Code, response.Body.String())
				require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
			}
		})
	}
}

func TestWorkflowRoutesReportUnavailableAndExpiredHistory(t *testing.T) {
	t.Parallel()

	credentials := adminAuthentication{owner: uuid.New(), administrator: true}
	for _, failure := range []struct {
		err    error
		status int
	}{{models.ErrWorkflowUnavailable, 503}, {models.ErrWorkflowNotFound, 404}, {models.ErrWorkflowFilter, 400}} {
		server := api.NewServer(api.Options{Auth: auth.NewService(credentials, credentials), WorkflowRuns: workflowService{failure: failure.err}})
		response := adminRequest(t, server, http.MethodGet, "/workflows", "", "fixture")
		require.Equal(t, failure.status, response.Code, response.Body.String())
	}
}

func TestWorkflowDetailsPreserveEscapedWorkflowIDs(t *testing.T) {
	t.Parallel()

	credentials := adminAuthentication{owner: uuid.New(), administrator: true}

	var request models.WorkflowRunRequest

	service := workflowService{request: &request}
	server := api.NewServer(api.Options{Auth: auth.NewService(credentials, credentials), WorkflowRuns: service})
	id := "strava/backfill/an import"
	run := uuid.New()
	response := adminRequest(t, server, http.MethodGet, "/workflows/"+url.PathEscape(id)+"/runs/"+run.String(), "", "fixture")
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	require.Equal(t, id, request.WorkflowID)
	require.Equal(t, run, request.RunID)
}
