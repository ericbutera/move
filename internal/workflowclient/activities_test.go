package workflowclient_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/workflowclient"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/mocks"
)

func TestReprocessingKeepsSourceAndExpectedSelectionWhileAllocatingANewSnapshot(t *testing.T) {
	t.Parallel()

	engine := &mocks.Client{}
	replacement := activity.Replacement{
		Source:   activity.Import{UserID: uuid.New()},
		Expected: activity.Reference{ID: uuid.New(), RecordingID: uuid.New()},
	}

	engine.On("ExecuteWorkflow", mock.Anything, mock.Anything, workflows.ReprocessWorkflow, mock.Anything).
		Run(func(arguments mock.Arguments) {
			queued, ok := arguments.Get(3).(activity.Replacement)
			require.True(t, ok)
			require.Equal(t, replacement.Source, queued.Source)
			require.Equal(t, replacement.Expected, queued.Expected)
			require.NotEqual(t, uuid.Nil, queued.RecordingID)
			require.NotEqual(t, queued.Expected.RecordingID, queued.RecordingID)
		}).Return(nil, nil).Once()
	require.NoError(t, workflowclient.New(engine).Reprocess(t.Context(), replacement))
	engine.AssertExpectations(t)
}
