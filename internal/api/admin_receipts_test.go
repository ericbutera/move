package api_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type adminReceiptRepository struct {
	adminListRepository

	receipt models.AdminReceipt
	failure error
}

func (repository *adminReceiptRepository) Receipt(context.Context, uuid.UUID) (models.AdminReceipt, error) {
	return repository.receipt, repository.failure
}

type adminReceiptJobs struct {
	execution  models.AdminReceiptExecution
	receipt    models.AdminReceipt
	workflowID string
	runID      uuid.UUID
	failure    error
}

func (jobs *adminReceiptJobs) ReceiptExecution(_ context.Context, id string) (models.AdminReceiptExecution, error) {
	jobs.workflowID = id

	return jobs.execution, jobs.failure
}

func (jobs *adminReceiptJobs) RerunReceipt(_ context.Context, receipt models.AdminReceipt, runID uuid.UUID) error {
	jobs.receipt, jobs.runID = receipt, runID

	return jobs.failure
}

func TestAdminReceiptRerunUsesTheSavedRecipientAndInspectedRun(t *testing.T) {
	t.Parallel()

	repository := &adminReceiptRepository{receipt: models.AdminReceipt{ID: uuid.New(), UserID: uuid.New(), DeliveryID: uuid.New(), WorkflowID: "saved-workflow"}}
	jobs := &adminReceiptJobs{execution: models.AdminReceiptExecution{RunID: uuid.New(), Status: "failed", CanRerun: true}}
	server := adminServer(services.NewAdmin(repository, nil, nil, jobs), "admin")
	path := "/integrations/receipts/" + repository.receipt.ID.String()
	status := adminRequest(t, server, http.MethodGet, path, "", "fixture")
	require.Equal(t, http.StatusOK, status.Code, status.Body.String())
	require.Contains(t, status.Body.String(), `"can_rerun":true`)
	require.Equal(t, repository.receipt.WorkflowID, jobs.workflowID)

	result := adminRequest(t, server, http.MethodPost, path+"/rerun", fmt.Sprintf(`{"run_id":%q}`, jobs.execution.RunID), "fixture")
	require.Equal(t, http.StatusAccepted, result.Code, result.Body.String())
	require.Equal(t, "no-store", result.Header().Get("Cache-Control"))
	require.Equal(t, repository.receipt, jobs.receipt)
	require.Equal(t, jobs.execution.RunID, jobs.runID)
}

func TestAdminReceiptActionsPreserveNotFoundConflictAndUnavailableResponses(t *testing.T) {
	t.Parallel()

	for _, example := range []struct {
		failure error
		status  int
	}{
		{models.ErrAdminNotFound, http.StatusNotFound},
		{models.ErrAdminReceiptState, http.StatusConflict},
		{models.ErrAdminReceiptUnavailable, http.StatusServiceUnavailable},
	} {
		t.Run(http.StatusText(example.status), func(t *testing.T) {
			t.Parallel()

			repository := &adminReceiptRepository{}
			if errors.Is(example.failure, models.ErrAdminNotFound) {
				repository.failure = example.failure
			}

			jobs := &adminReceiptJobs{failure: example.failure}
			server := adminServer(services.NewAdmin(repository, nil, nil, jobs), "admin")
			result := adminRequest(t, server, http.MethodPost, "/integrations/receipts/"+uuid.NewString()+"/rerun",
				fmt.Sprintf(`{"run_id":%q}`, uuid.New()), "fixture")
			require.Equal(t, example.status, result.Code, result.Body.String())
		})
	}
}
