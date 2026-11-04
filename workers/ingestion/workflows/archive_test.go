package workflows_test

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	sdkactivity "go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
)

const readArchiveActivity = "fixture.read-archive-batch"

func testArchiveWorkspace() activity.ArchiveWorkspace {
	return activity.ArchiveWorkspace{ID: strings.Repeat("a", 64)}
}

func archiveEnvironment() *testsuite.TestWorkflowEnvironment {
	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()
	steps := &ingestion.Activities{}

	env.RegisterActivityWithOptions(
		func(context.Context, activity.Import, activity.ArchiveWorkspace,
			activity.ArchivePosition,
		) (activity.ArchiveBatch, error) {
			return activity.ArchiveBatch{}, nil
		}, sdkactivity.RegisterOptions{Name: readArchiveActivity},
	)
	env.RegisterActivityWithOptions(
		steps.RecordArchiveBatch, sdkactivity.RegisterOptions{Name: workflows.ArchiveReportActivity},
	)
	env.RegisterWorkflowWithOptions(workflows.ActivityImport,
		workflow.RegisterOptions{Name: workflows.ImportWorkflow})

	return env
}

func importArchive(ctx workflow.Context, source activity.Import, workspace activity.ArchiveWorkspace,
	cursor activity.ArchiveCursor,
) (activity.ArchiveResult, error) {
	return workflows.ImportArchive(ctx, source, workspace, cursor, activity.ProviderGarmin, readArchiveActivity)
}

func TestArchiveKeepsSuccessesAndAllowsExactlyTwoPercentFailure(t *testing.T) {
	t.Parallel()

	for _, total := range []int{49, 50} {
		t.Run(strconv.Itoa(total), func(t *testing.T) {
			t.Parallel()

			env := archiveEnvironment()
			source := activity.Import{RawActivity: "file:///ride.gpx"}
			descriptor := activity.Source(source)
			cursor := activity.ArchiveCursor{
				Result: activity.ArchiveResult{Total: total - 2, Processed: total - 2},
			}
			batch := activity.ArchiveBatch{
				Next: activity.ArchivePosition{Index: 2}, Done: true,
				Entries: []activity.ArchiveEntry{
					{Filename: "bad.fit", Error: "Invalid recording"},
					{Index: 1, Filename: "good.gpx", Source: &descriptor},
				},
			}
			env.OnActivity(readArchiveActivity, mock.Anything, source, testArchiveWorkspace(), cursor.Position).
				Return(batch, nil).Once()
			env.OnWorkflow(workflows.ImportWorkflow, mock.Anything, source).Return("saved-recording", nil).Once()
			env.OnActivity(workflows.ArchiveReportActivity, mock.Anything, mock.Anything).
				Return(activity.ObjectReference{URI: "report"}, nil).Once()
			env.ExecuteWorkflow(importArchive, source, testArchiveWorkspace(), cursor)

			var result activity.ArchiveResult

			if total == 50 {
				require.NoError(t, env.GetWorkflowError())
				require.NoError(t, env.GetWorkflowResult(&result))
			} else {
				var failure *temporal.ApplicationError
				require.ErrorAs(t, env.GetWorkflowError(), &failure)
				require.Equal(t, "ArchiveFailed", failure.Type())
				require.NoError(t, failure.Details(&result))
			}

			require.Equal(t, total, result.Total)
			require.Equal(t, total-1, result.Processed)
			require.Equal(t, 1, result.Failed)
			require.Len(t, result.Errors, 1)
			require.NotNil(t, result.Report)
			env.AssertExpectations(t)
		})
	}
}

func TestArchiveContinuationCarriesOnlySettledCursorCountsAndReport(t *testing.T) {
	t.Parallel()

	env := archiveEnvironment()
	source := activity.Import{RawActivity: "file:///next.gpx"}
	descriptor := activity.Source(source)
	previous := activity.ObjectReference{URI: "previous-report"}
	cursor := activity.ArchiveCursor{
		Position: activity.ArchivePosition{Index: 50},
		Result:   activity.ArchiveResult{Total: 50, Processed: 50, Report: &previous},
	}
	batch := activity.ArchiveBatch{Next: activity.ArchivePosition{Index: 52}, Entries: []activity.ArchiveEntry{
		{Index: 50, Filename: "next.gpx", Source: &descriptor}, {Index: 51, Filename: "bad.fit", Error: "Invalid"},
	}}
	env.OnActivity(readArchiveActivity, mock.Anything, source, testArchiveWorkspace(), cursor.Position).
		Return(batch, nil).Once()
	env.OnWorkflow(workflows.ImportWorkflow, mock.Anything, source).Return("next-recording", nil).Once()
	env.OnActivity(workflows.ArchiveReportActivity, mock.Anything,
		mock.MatchedBy(func(batch activity.ArchiveReportBatch) bool {
			return batch.Previous != nil && *batch.Previous == previous && len(batch.Items) == 2 &&
				batch.Items[0].RecordingID == "next-recording"
		})).Return(activity.ObjectReference{URI: "new-report"}, nil).Once()
	env.ExecuteWorkflow(importArchive, source, testArchiveWorkspace(), cursor)

	var continuation *workflow.ContinueAsNewError
	require.ErrorAs(t, env.GetWorkflowError(), &continuation)

	var (
		saved          activity.ArchiveCursor
		savedSource    activity.Import
		savedWorkspace activity.ArchiveWorkspace
	)
	require.NoError(t,
		converter.GetDefaultDataConverter().FromPayloads(continuation.Input, &savedSource, &savedWorkspace, &saved))
	require.Equal(t, source, savedSource)
	require.Equal(t, testArchiveWorkspace(), savedWorkspace)
	require.Equal(t, batch.Next, saved.Position)
	require.Equal(t, 52, saved.Result.Total)
	require.Equal(t, 51, saved.Result.Processed)
	require.Equal(t, 1, saved.Result.Failed)
	require.Equal(t, "new-report", saved.Result.Report.URI)
	size, err := activity.ArchivePayloadSize([]any{savedSource, saved})
	require.NoError(t, err)
	require.Less(t, size, 8*1024)
	env.AssertExpectations(t)
}

func TestArchiveDoesNotContinueWhenItsReportCannotBeSaved(t *testing.T) {
	t.Parallel()

	env := archiveEnvironment()
	source := activity.Import{}
	batch := activity.ArchiveBatch{
		Next: activity.ArchivePosition{Index: 1}, Entries: []activity.ArchiveEntry{{Error: "Invalid"}},
	}
	env.OnActivity(readArchiveActivity, mock.Anything, source, testArchiveWorkspace(), activity.ArchivePosition{}).
		Return(batch, nil).Once()
	env.OnActivity(workflows.ArchiveReportActivity, mock.Anything, mock.Anything).
		Return(activity.ObjectReference{}, temporal.NewNonRetryableApplicationError("storage unavailable", "Storage", nil)).
		Once()
	env.ExecuteWorkflow(importArchive, source, testArchiveWorkspace(), activity.ArchiveCursor{})

	var failure *temporal.ApplicationError
	require.ErrorAs(t, env.GetWorkflowError(), &failure)
	require.Equal(t, "Storage", failure.Type())

	var continuation *workflow.ContinueAsNewError
	require.NotErrorAs(t, env.GetWorkflowError(), &continuation)
	env.AssertExpectations(t)
}

func TestArchiveSkipOnlyBatchContinuesWithoutAnEmptyReport(t *testing.T) {
	t.Parallel()

	env := archiveEnvironment()
	source := activity.Import{}
	batch := activity.ArchiveBatch{Next: activity.ArchivePosition{Index: 50}, Skipped: 50}
	env.OnActivity(readArchiveActivity, mock.Anything, source, testArchiveWorkspace(), activity.ArchivePosition{}).
		Return(batch, nil).Once()
	env.ExecuteWorkflow(importArchive, source, testArchiveWorkspace(), activity.ArchiveCursor{})

	var continuation *workflow.ContinueAsNewError
	require.ErrorAs(t, env.GetWorkflowError(), &continuation)

	var (
		saved          activity.ArchiveCursor
		savedSource    activity.Import
		savedWorkspace activity.ArchiveWorkspace
	)
	require.NoError(t,
		converter.GetDefaultDataConverter().FromPayloads(continuation.Input, &savedSource, &savedWorkspace, &saved))
	require.Equal(t, batch.Next, saved.Position)
	require.Equal(t, 50, saved.Result.Skipped)
	require.Zero(t, saved.Result.Total)
	require.Nil(t, saved.Result.Report)
	env.AssertExpectations(t)
}

func TestArchiveRejectsInvalidProgressAndOversizedWireArguments(t *testing.T) {
	t.Parallel()

	for name, batch := range map[string]activity.ArchiveBatch{
		"no progress":     {},
		"duplicate entry": {Done: true, Entries: []activity.ArchiveEntry{{Error: "bad"}, {Error: "bad"}}},
		"too many skips":  {Done: true, Skipped: 51},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			env := archiveEnvironment()
			source := activity.Import{}
			env.OnActivity(readArchiveActivity, mock.Anything, source, testArchiveWorkspace(), activity.ArchivePosition{}).
				Return(batch, nil).Once()
			env.ExecuteWorkflow(importArchive, source, testArchiveWorkspace(), activity.ArchiveCursor{})

			var failure *temporal.ApplicationError
			require.ErrorAs(t, env.GetWorkflowError(), &failure)
			require.Equal(t, "InvalidArchive", failure.Type())
			env.AssertExpectations(t)
		})
	}

	env := archiveEnvironment()
	env.ExecuteWorkflow(importArchive, activity.Import{
		RawActivity: strings.Repeat("x", activity.MaxArchivePayloadBytes),
	}, testArchiveWorkspace(), activity.ArchiveCursor{})

	var failure *temporal.ApplicationError
	require.ErrorAs(t, env.GetWorkflowError(), &failure)
	require.True(t, failure.NonRetryable())
	require.Equal(t, "InvalidArchive", failure.Type())
}

func TestArchiveBoundsChildErrorsBeforeReporting(t *testing.T) {
	t.Parallel()

	env := archiveEnvironment()
	source := activity.Import{RawActivity: "file:///ride.gpx"}
	descriptor := activity.Source(source)
	cursor := activity.ArchiveCursor{
		Result: activity.ArchiveResult{Total: 5000, Processed: 5000},
	}

	batch := activity.ArchiveBatch{Done: true, Next: activity.ArchivePosition{Index: 50}}
	for index := range 50 {
		batch.Entries = append(batch.Entries, activity.ArchiveEntry{
			Index: index, Filename: "ride.gpx", Source: &descriptor,
		})
	}

	env.OnActivity(readArchiveActivity, mock.Anything, source, testArchiveWorkspace(), cursor.Position).
		Return(batch, nil).Once()
	env.OnWorkflow(workflows.ImportWorkflow, mock.Anything, source).
		Return("", temporal.NewNonRetryableApplicationError(strings.Repeat("<", 512), "InvalidRecording", nil)).Times(50)
	env.OnActivity(workflows.ArchiveReportActivity, mock.Anything,
		mock.MatchedBy(func(batch activity.ArchiveReportBatch) bool {
			return len(batch.Items) == 50 && len(batch.Items[0].Error) <= 128 &&
				activity.ValidateArchivePayload(batch) == nil
		})).Return(activity.ObjectReference{URI: "report"}, nil).Once()
	env.ExecuteWorkflow(importArchive, source, testArchiveWorkspace(), cursor)
	require.NoError(t, env.GetWorkflowError())

	var result activity.ArchiveResult
	require.NoError(t, env.GetWorkflowResult(&result))
	require.Equal(t, 50, result.Failed)
	require.Len(t, result.Errors, 20)
	require.NoError(t, activity.ValidateArchivePayload(result))
	env.AssertExpectations(t)
}

func TestCancelledArchiveItemStopsRemainingEntries(t *testing.T) {
	t.Parallel()

	env := archiveEnvironment()
	source := activity.Import{RawActivity: "file:///ride.gpx"}
	descriptor := activity.Source(source)
	batch := activity.ArchiveBatch{
		Next: activity.ArchivePosition{Index: 2}, Done: true,
		Entries: []activity.ArchiveEntry{{Source: &descriptor}, {Index: 1, Source: &descriptor}},
	}
	env.OnActivity(readArchiveActivity, mock.Anything, source, testArchiveWorkspace(), activity.ArchivePosition{}).
		Return(batch, nil).Once()
	env.OnWorkflow(workflows.ImportWorkflow, mock.Anything, source).Return("", temporal.NewCanceledError()).Once()
	env.ExecuteWorkflow(importArchive, source, testArchiveWorkspace(), activity.ArchiveCursor{})
	require.True(t, temporal.IsCanceledError(env.GetWorkflowError()))
	env.AssertNotCalled(t, workflows.ArchiveReportActivity, mock.Anything, mock.Anything)
	env.AssertExpectations(t)
}
