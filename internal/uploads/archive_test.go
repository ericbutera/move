package uploads_test

import (
	"bytes"
	"io"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	fixtures "github.com/ericbutera/move/internal/testutil/archivefixtures"
	"github.com/ericbutera/move/internal/testutil/storage"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/mocks"
)

func TestArchiveRetainedBeforeEnqueueAndRetry(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	engine := &mocks.Client{}
	service := uploads.NewService(objects, engine, nil)

	var retained activity.Import

	engine.On("ExecuteWorkflow", mock.Anything, mock.Anything, workflows.BulkUploadWorkflow,
		mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		source, ok := args.Get(3).(activity.Import)
		require.True(t, ok)

		retained = source
		data, err := objects.ReadRawActivity(t.Context(), source)
		require.NoError(t, err)
		require.NotEmpty(t, data)
	}).Return(nil, io.ErrUnexpectedEOF).Once()

	owner := uuid.New()
	_, err := service.UploadArchive(t.Context(), owner, "strava.zip", activity.ProviderStrava,
		bytes.NewReader(fixtures.ZIP(t, map[string][]byte{"activities.csv": []byte("CSV")})))
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	source, err := objects.ArchiveSource(t.Context(), owner, retained.SHA256)
	require.NoError(t, err)
	require.Equal(t, retained, source)
	engine.On("ExecuteWorkflow", mock.Anything, mock.MatchedBy(func(options client.StartWorkflowOptions) bool {
		return options.TaskQueue == workflows.TaskQueue && options.ID != ""
	}), workflows.BulkUploadWorkflow, retained, mock.Anything).
		Return(nil, serviceerror.NewWorkflowExecutionAlreadyStarted("already running", "request", "run")).Once()

	result, err := service.UploadArchive(t.Context(), owner, "strava.zip", activity.ProviderStrava,
		bytes.NewReader(fixtures.ZIP(t, map[string][]byte{"activities.csv": []byte("CSV")})))
	require.NoError(t, err)
	require.Equal(t, "strava-"+retained.SHA256, result.ID)
	_, err = service.RetryArchive(t.Context(), owner, result.ID+"-1-1")
	require.ErrorIs(t, err, activity.ErrNotFound)
	_, err = service.RetryArchive(t.Context(), uuid.New(), result.ID)
	require.ErrorIs(t, err, activity.ErrNotFound)
	engine.AssertExpectations(t)
}

func TestArchiveRejectsNonZIPBeforeEnqueue(t *testing.T) {
	t.Parallel()

	engine := &mocks.Client{}
	service := uploads.NewService(storage.Objects(t), engine, nil)
	_, err := service.UploadArchive(t.Context(), uuid.New(), "bad.zip", activity.ProviderGarmin,
		bytes.NewBufferString("not a ZIP"))
	require.ErrorIs(t, err, uploads.ErrUnsupportedArchive)
	engine.AssertNotCalled(t, "ExecuteWorkflow", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestExplicitReprocessAllowsACompletedArchiveToStartFresh(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	engine := &mocks.Client{}
	service := uploads.NewService(objects, engine, nil)
	owner := uuid.New()

	engine.On("ExecuteWorkflow", mock.Anything, mock.MatchedBy(func(options client.StartWorkflowOptions) bool {
		return options.WorkflowIDReusePolicy == enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY
	}), workflows.BulkUploadWorkflow, mock.Anything, mock.Anything).Return(nil, nil).Once()

	accepted, err := service.UploadArchive(t.Context(), owner, "strava.zip", activity.ProviderStrava,
		bytes.NewReader(fixtures.ZIP(t, map[string][]byte{"activities.csv": []byte("CSV")})))
	require.NoError(t, err)
	engine.On("ExecuteWorkflow", mock.Anything, mock.MatchedBy(func(options client.StartWorkflowOptions) bool {
		return options.WorkflowIDReusePolicy == enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE
	}), workflows.BulkUploadWorkflow, mock.Anything, mock.Anything).Return(nil, nil).Once()

	restarted, err := service.RetryArchive(t.Context(), owner, accepted.ID)
	require.NoError(t, err)
	require.Equal(t, accepted.ID, restarted.ID)
	require.Equal(t, "running", restarted.Status)
	engine.AssertExpectations(t)
}
