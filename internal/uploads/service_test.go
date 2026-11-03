package uploads_test

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/testutil/storage"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/mocks"
)

type uploadHistory struct {
	pageCalls int
	receipts  []activity.Upload
	outcomes  []activity.UploadOutcome
}

func (history *uploadHistory) Create(_ context.Context, _ uuid.UUID, receipt activity.Upload) error {
	history.receipts = append(history.receipts, receipt)

	return nil
}

func (history *uploadHistory) Update(_ context.Context, outcome activity.UploadOutcome) error {
	history.outcomes = append(history.outcomes, outcome)

	return nil
}

func (history *uploadHistory) FindPage(context.Context,
	uuid.UUID,
	models.UploadListRequest,
) ([]activity.Upload, error) {
	history.pageCalls++

	return history.receipts, nil
}

func TestManualUploadRetainsOriginalAndReceiptBeforeEnqueue(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	engine := &mocks.Client{}
	history := &uploadHistory{}
	service := uploads.NewService(objects, engine, history)
	owner := uuid.New()

	engine.On("ExecuteWorkflow", mock.Anything, mock.Anything, workflows.ManualUploadWorkflow, mock.Anything).
		Run(func(arguments mock.Arguments) {
			require.Len(t, history.receipts, 1)

			source, ok := arguments.Get(3).(activity.Import)
			require.True(t, ok)
			bytes, err := objects.ReadRawActivity(t.Context(), source)
			require.NoError(t, err)
			require.Equal(t, "original", string(bytes))
		}).Return(nil, nil).Once()

	receipt, err := service.UploadActivity(t.Context(), owner, "Morning.gpx", []byte("original"))
	require.NoError(t, err)
	require.Equal(t, "queued", receipt.Status)
	require.Equal(t, "Morning.gpx", receipt.Filename)
	require.Equal(t, int64(8), receipt.SizeBytes)
	engine.AssertExpectations(t)
}

func TestEnqueueFailureIsVisibleInSavedUploadHistory(t *testing.T) {
	t.Parallel()

	engine := &mocks.Client{}
	history := &uploadHistory{}
	service := uploads.NewService(storage.Objects(t), engine, history)
	engine.On("ExecuteWorkflow", mock.Anything, mock.Anything, workflows.ManualUploadWorkflow, mock.Anything).
		Return(nil, io.ErrUnexpectedEOF).Once()

	receipt, err := service.UploadActivity(t.Context(), uuid.New(), "Morning.gpx", []byte("original"))
	require.NoError(t, err)
	require.Equal(t, "failed", receipt.Status)
	require.NotNil(t, receipt.Message)
	require.Len(t, history.outcomes, 1)
	require.Equal(t, receipt.ID, history.outcomes[0].ID)
	engine.AssertExpectations(t)
}

func TestHistoryReconcilesVisibleReceiptsAndRetainsTheLookaheadRow(t *testing.T) {
	t.Parallel()

	first, extra := uuid.New(), uuid.New()
	history := &uploadHistory{receipts: []activity.Upload{
		{ID: first, Filename: "first.fit", CreatedAt: time.Now().Add(-2 * time.Minute), Status: "processing"},
		{ID: extra, Filename: "second.fit", CreatedAt: time.Now().Add(-2 * time.Minute), Status: "processing"},
	}}
	engine := &mocks.Client{}
	engine.On("DescribeWorkflowExecution", mock.Anything, first.String(), "").
		Return(nil, &serviceerror.NotFound{}).Once()
	service := uploads.NewService(nil, engine, history)
	rows, err := service.History(t.Context(), uuid.New(), models.UploadListRequest{Limit: 1})
	require.NoError(t, err)
	require.Len(t, rows, 2)
	require.Equal(t, "failed", rows[0].Status)
	require.Equal(t, "processing", rows[1].Status)
	require.Len(t, history.outcomes, 1)
	require.Equal(t, first, history.outcomes[0].ID)
	engine.AssertExpectations(t)
}
