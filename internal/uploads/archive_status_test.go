package uploads_test

import (
	"bytes"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/testutil/storage"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	common "go.temporal.io/api/common/v1"
	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	execution "go.temporal.io/api/workflow/v1"
	service "go.temporal.io/api/workflowservice/v1"
	"go.temporal.io/sdk/mocks"
)

func TestArchiveStatusUsesOwnerAndCompletedResult(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	engine := &mocks.Client{}
	uploader := uploads.NewService(objects, engine, nil)
	owner := uuid.New()

	engine.On("ExecuteWorkflow", mock.Anything, mock.Anything, workflows.BulkUploadWorkflow, mock.Anything, mock.Anything).
		Return(nil, nil).Once()

	accepted, err := uploader.UploadArchive(t.Context(), owner, "history.zip", activity.ProviderStrava,
		bytes.NewReader([]byte{'P', 'K', 3, 4, 0}))
	require.NoError(t, err)

	description := &service.DescribeWorkflowExecutionResponse{
		WorkflowExecutionInfo: &execution.WorkflowExecutionInfo{
			Status:    enums.WORKFLOW_EXECUTION_STATUS_COMPLETED,
			Execution: &common.WorkflowExecution{RunId: "run"},
		},
	}
	engine.On("DescribeWorkflowExecution", mock.Anything, mock.Anything, "").Return(description, nil).Once()

	run := &mocks.WorkflowRun{}
	run.On("Get", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		result, ok := args.Get(1).(*activity.ArchiveResult)
		require.True(t, ok)

		*result = activity.ArchiveResult{
			Total: 50, Processed: 49, Failed: 1,
			Errors: []activity.ArchiveError{{Filename: "bad.fit", Message: "Invalid recording"}},
			Report: &activity.ObjectReference{URI: "private-report"},
		}
	}).Return(nil).Once()
	engine.On("GetWorkflow", mock.Anything, mock.Anything, "run").Return(run).Once()

	result, err := uploader.ArchiveStatus(t.Context(), owner, accepted.ID)
	require.NoError(t, err)
	require.Equal(t, "partial", result.Status)
	require.Equal(t, 49, result.Summary.Processed)
	require.Len(t, result.Summary.Errors, 1)
	_, err = uploader.ArchiveStatus(t.Context(), uuid.New(), accepted.ID)
	require.ErrorIs(t, err, activity.ErrNotFound)
	engine.AssertExpectations(t)
	run.AssertExpectations(t)
}

func TestArchiveStatusRetainsRetryAfterHistoryExpiry(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	engine := &mocks.Client{}
	uploader := uploads.NewService(objects, engine, nil)
	owner := uuid.New()

	engine.On("ExecuteWorkflow", mock.Anything, mock.Anything, workflows.BulkUploadWorkflow, mock.Anything, mock.Anything).
		Return(nil, nil).Once()

	accepted, err := uploader.UploadArchive(t.Context(), owner, "history.zip", activity.ProviderGarmin,
		bytes.NewReader([]byte{'P', 'K', 3, 4, 0}))
	require.NoError(t, err)
	engine.On("DescribeWorkflowExecution", mock.Anything, mock.Anything, "").
		Return(nil, serviceerror.NewNotFound("history expired")).Once()

	result, err := uploader.ArchiveStatus(t.Context(), owner, accepted.ID)
	require.NoError(t, err)
	require.Equal(t, "retained", result.Status)
	engine.AssertExpectations(t)
}
