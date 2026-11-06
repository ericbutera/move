package uploads_test

import (
	"bytes"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/testutil/storage"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	common "go.temporal.io/api/common/v1"
	enums "go.temporal.io/api/enums/v1"
	execution "go.temporal.io/api/workflow/v1"
	service "go.temporal.io/api/workflowservice/v1"
	"go.temporal.io/sdk/mocks"
)

type archiveStatusFixture struct {
	uploader *uploads.Service
	engine   *mocks.Client
	owner    uuid.UUID
	id       string
}

func retainedArchive(t *testing.T) archiveStatusFixture {
	t.Helper()

	engine := &mocks.Client{}
	uploader := uploads.NewService(storage.Objects(t), engine, nil)
	owner := uuid.New()

	engine.On("ExecuteWorkflow", mock.Anything, mock.Anything, workflows.BulkUploadWorkflow, mock.Anything, mock.Anything).
		Return(nil, nil).Once()

	accepted, err := uploader.UploadArchive(t.Context(), owner, "history.zip", activity.ProviderGarmin,
		bytes.NewReader([]byte{'P', 'K', 3, 4, 0}))
	require.NoError(t, err)
	t.Cleanup(func() { engine.AssertExpectations(t) })

	return archiveStatusFixture{uploader: uploader, engine: engine, owner: owner, id: accepted.ID}
}

func (fixture archiveStatusFixture) describe(status enums.WorkflowExecutionStatus) *service.DescribeWorkflowExecutionResponse {
	description := &service.DescribeWorkflowExecutionResponse{
		WorkflowExecutionInfo: &execution.WorkflowExecutionInfo{
			Status: status, Execution: &common.WorkflowExecution{RunId: "run"},
		},
	}
	fixture.engine.On("DescribeWorkflowExecution", mock.Anything, mock.Anything, "").Return(description, nil).Once()

	return description
}

func (fixture archiveStatusFixture) result(t *testing.T, completed activity.ArchiveResult, err error) {
	t.Helper()

	run := &mocks.WorkflowRun{}
	run.On("Get", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		if err == nil {
			result, ok := args.Get(1).(*activity.ArchiveResult)
			require.True(t, ok)

			*result = completed
		}
	}).Return(err).Once()
	fixture.engine.On("GetWorkflow", mock.Anything, mock.Anything, "run").Return(run).Once()
	t.Cleanup(func() { run.AssertExpectations(t) })
}

func (fixture archiveStatusFixture) status(t *testing.T) models.ArchiveStatus {
	t.Helper()

	result, err := fixture.uploader.ArchiveStatus(t.Context(), fixture.owner, fixture.id)
	require.NoError(t, err)

	return result
}
