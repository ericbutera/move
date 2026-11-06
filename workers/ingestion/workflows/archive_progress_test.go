package workflows_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestArchiveQueryIncludesSettledContinuationAndCurrentBatch(t *testing.T) {
	t.Parallel()

	env := archiveEnvironment()
	source := activity.Import{RawActivity: "file:///ride.gpx"}
	descriptor := activity.Source(source)
	cursor := activity.ArchiveCursor{Position: activity.ArchivePosition{Index: 50}, Result: activity.ArchiveResult{Total: 50, Processed: 50}}
	batch := activity.ArchiveBatch{Done: true, Next: activity.ArchivePosition{Index: 52}, Entries: []activity.ArchiveEntry{{Index: 50, Source: &descriptor}, {Index: 51, Source: &descriptor}}}
	env.OnActivity(readArchiveActivity, mock.Anything, source, testArchiveWorkspace(), cursor.Position).Return(batch, nil).Once()
	env.OnWorkflow(workflows.ImportWorkflow, mock.Anything, source).Return("saved", nil).After(2 * time.Second).Times(2)
	env.OnActivity(workflows.ArchiveReportActivity, mock.Anything, mock.Anything).Return(activity.ObjectReference{URI: "report"}, nil).Once()
	env.RegisterDelayedCallback(func() {
		value, err := env.QueryWorkflow(workflows.ArchiveProgressQuery)
		require.NoError(t, err)

		var progress activity.ArchiveResult
		require.NoError(t, value.Get(&progress))
		require.Equal(t, 51, progress.Processed)
		require.Equal(t, 52, progress.Total)
	}, 3*time.Second)
	env.ExecuteWorkflow(importArchive, source, testArchiveWorkspace(), cursor)
	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}
