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

func archiveEnvironment(version workflow.Version) *testsuite.TestWorkflowEnvironment {
	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()

	steps := &ingestion.Activities{}
	env.RegisterActivityWithOptions(
		steps.ReadArchiveBatch, sdkactivity.RegisterOptions{Name: workflows.ArchiveBatchActivity},
	)
	env.RegisterActivityWithOptions(
		steps.RecordArchiveBatch, sdkactivity.RegisterOptions{Name: workflows.ArchiveReportActivity},
	)
	env.RegisterActivityWithOptions(
		steps.FinishArchiveReport, sdkactivity.RegisterOptions{Name: workflows.ArchiveFinishActivity},
	)
	env.RegisterWorkflowWithOptions(workflows.ActivityImport, workflow.RegisterOptions{Name: workflows.ImportWorkflow})

	env.OnGetVersion("external-archive-report-index", workflow.DefaultVersion, 1).Return(version)

	return env
}

func TestArchiveKeepsSuccessesAndAllowsExactlyTwoPercentFailure(t *testing.T) {
	t.Parallel()

	for _, total := range []int{49, 50} {
		t.Run(strconv.Itoa(total), func(t *testing.T) {
			t.Parallel()

			env := archiveEnvironment(1)
			source := activity.Import{RawActivity: "file:///ride.gpx"}
			descriptor := activity.Source(source)
			cursor := activity.ArchiveCursor{
				Manifest: activity.ArchiveManifest{URI: "manifest", Total: total},
				Result:   activity.ArchiveResult{Total: total, Processed: total - 2},
			}
			batch := activity.ArchiveBatch{Next: total, Done: true, Entries: []activity.ArchiveEntry{
				{Filename: "bad.fit", Error: "Invalid recording"}, {Index: 1, Filename: "good.gpx", Source: &descriptor},
			}}
			env.OnActivity(workflows.ArchiveBatchActivity, mock.Anything, source, cursor.Manifest, 0).Return(batch, nil).Once()
			env.OnWorkflow(workflows.ImportWorkflow, mock.Anything, source).Return("saved-recording", nil).Once()
			env.OnActivity(workflows.ArchiveReportActivity, mock.Anything, mock.Anything).
				Return(activity.ObjectReference{URI: "report-index"}, nil).Once()
			env.ExecuteWorkflow(workflows.ExtractActivities, source, cursor, "unused-extraction")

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

			require.Equal(t, total-1, result.Processed)
			require.Equal(t, 1, result.Failed)
			require.Len(t, result.Errors, 1)
			require.NotNil(t, result.Report)
			env.AssertExpectations(t)
		})
	}
}

func TestArchiveContinuesWithBoundedDescriptors(t *testing.T) {
	t.Parallel()

	env := archiveEnvironment(1)
	env.RegisterActivityWithOptions(func(context.Context, activity.Import) (activity.ArchiveManifest, error) {
		return activity.ArchiveManifest{}, nil
	}, sdkactivity.RegisterOptions{Name: "extract-fixture"})

	source := activity.Import{}
	manifest := activity.ArchiveManifest{URI: "manifest", Total: 51, Provider: activity.ProviderGarmin}
	env.OnActivity("extract-fixture", mock.Anything, source).Return(manifest, nil).Once()
	env.OnActivity(workflows.ArchiveBatchActivity, mock.Anything, source, manifest, 0).
		Return(activity.ArchiveBatch{Entries: []activity.ArchiveEntry{{Error: "Invalid"}}, Next: 1}, nil).Once()
	env.OnActivity(workflows.ArchiveReportActivity, mock.Anything, mock.Anything).
		Return(activity.ObjectReference{URI: "page"}, nil).Once()
	env.ExecuteWorkflow(workflows.ExtractActivities, source, activity.ArchiveCursor{}, "extract-fixture")

	var continuation *workflow.ContinueAsNewError
	require.ErrorAs(t, env.GetWorkflowError(), &continuation)
	env.AssertNotCalled(t, workflows.ArchiveFinishActivity, mock.Anything, mock.Anything, mock.Anything)
	env.AssertExpectations(t)
}

func TestArchiveContinuesFromSavedImportOffset(t *testing.T) {
	t.Parallel()

	env := archiveEnvironment(1)
	source := activity.Import{RawActivity: "file:///next.gpx"}
	descriptor := activity.Source(source)
	previous := activity.ObjectReference{URI: "previous-results"}
	cursor := activity.ArchiveCursor{
		Offset: 50, ReportIndex: &previous,
		Manifest: activity.ArchiveManifest{URI: "manifest", Total: 51},
		Result:   activity.ArchiveResult{Total: 51, Processed: 50},
	}
	batch := activity.ArchiveBatch{
		Next: 51, Done: true,
		Entries: []activity.ArchiveEntry{{Index: 50, Filename: "next.gpx", Source: &descriptor}},
	}
	env.OnActivity(workflows.ArchiveBatchActivity, mock.Anything, source, cursor.Manifest, 50).Return(batch, nil).Once()
	env.OnWorkflow(workflows.ImportWorkflow, mock.Anything, source).Return("next-recording", nil).Once()

	next := activity.ObjectReference{URI: "next-results"}
	env.OnActivity(workflows.ArchiveReportActivity, mock.Anything,
		mock.MatchedBy(func(batch activity.ArchiveReportBatch) bool {
			return batch.Version == 1 && batch.Previous != nil && *batch.Previous == previous
		})).Return(next, nil).Once()
	env.AssertNotCalled(t, workflows.ArchiveFinishActivity, mock.Anything, mock.Anything, mock.Anything)
	env.ExecuteWorkflow(workflows.ExtractActivities, source, cursor, "must-not-extract-again")
	require.NoError(t, env.GetWorkflowError())

	var result activity.ArchiveResult
	require.NoError(t, env.GetWorkflowResult(&result))
	require.Equal(t, 51, result.Processed)
	require.Zero(t, result.Failed)
	env.AssertExpectations(t)
}

func TestArchiveContinuationKeepsOneReportReference(t *testing.T) {
	t.Parallel()

	env := archiveEnvironment(1)
	source := activity.Import{}
	previous := activity.ObjectReference{URI: "previous-index"}
	manifest := activity.ArchiveManifest{URI: "manifest", Total: 20000}
	cursor := activity.ArchiveCursor{Manifest: manifest, Offset: 50, ReportIndex: &previous}
	env.OnActivity(workflows.ArchiveBatchActivity, mock.Anything, source, manifest, 50).
		Return(activity.ArchiveBatch{Entries: []activity.ArchiveEntry{{Index: 50, Error: "invalid"}}, Next: 100}, nil).Once()

	next := activity.ObjectReference{URI: "next-index"}
	env.OnActivity(workflows.ArchiveReportActivity, mock.Anything,
		mock.MatchedBy(func(batch activity.ArchiveReportBatch) bool {
			return batch.Version == 1 && batch.Previous != nil && *batch.Previous == previous
		})).Return(next, nil).Once()
	env.ExecuteWorkflow(workflows.ExtractActivities, source, cursor, "must-not-extract")

	var continuation *workflow.ContinueAsNewError
	require.ErrorAs(t, env.GetWorkflowError(), &continuation)
	// The default converter stores each argument as its own JSON payload.
	require.Len(t, continuation.Input.GetPayloads(), 2)

	var (
		saved       activity.ArchiveCursor
		savedSource activity.Import
	)
	require.NoError(t, converter.GetDefaultDataConverter().FromPayloads(continuation.Input, &savedSource, &saved))
	require.Equal(t, source, savedSource)
	require.Equal(t, &next, saved.ReportIndex)
	require.Empty(t, saved.Reports)
	require.NoError(t, activity.ValidateArchivePayload(saved))
	env.AssertExpectations(t)
}

func TestLegacyArchiveCommandSequenceIsPreserved(t *testing.T) {
	t.Parallel()

	env := archiveEnvironment(workflow.DefaultVersion)
	source := activity.Import{}
	manifest := activity.ArchiveManifest{URI: "manifest", Total: 1}
	cursor := activity.ArchiveCursor{Manifest: manifest, Result: activity.ArchiveResult{Total: 1}}
	env.OnActivity(workflows.ArchiveBatchActivity, mock.Anything, source, manifest, 0).
		Return(activity.ArchiveBatch{Entries: []activity.ArchiveEntry{{Error: "invalid"}}, Next: 1, Done: true}, nil).Once()

	page := activity.ObjectReference{URI: "legacy-page"}
	env.OnActivity(workflows.ArchiveReportActivity, mock.Anything,
		mock.MatchedBy(func(batch activity.ArchiveReportBatch) bool {
			return batch.Version == 0 && batch.Previous == nil
		})).Return(page, nil).Once()
	env.OnActivity(workflows.ArchiveFinishActivity, mock.Anything, source, []activity.ObjectReference{page}).
		Return(activity.ObjectReference{URI: "legacy-index"}, nil).Once()
	env.ExecuteWorkflow(workflows.ExtractActivities, source, cursor, "unused")

	var failure *temporal.ApplicationError
	require.ErrorAs(t, env.GetWorkflowError(), &failure)
	require.Equal(t, "ArchiveFailed", failure.Type())
	env.AssertExpectations(t)
}

func TestOversizedArchiveCursorFailsBeforeActivities(t *testing.T) {
	t.Parallel()

	env := archiveEnvironment(1)
	source := activity.Import{OriginalFilename: strings.Repeat("x", activity.MaxArchivePayloadBytes)}
	env.ExecuteWorkflow(workflows.ExtractActivities, source, activity.ArchiveCursor{}, "must-not-extract")

	var failure *temporal.ApplicationError
	require.ErrorAs(t, env.GetWorkflowError(), &failure)
	require.True(t, failure.NonRetryable())
	require.Equal(t, "InvalidArchive", failure.Type())
}

func TestLegacyReportListMigratesBeforeANewContinuation(t *testing.T) {
	t.Parallel()

	env := archiveEnvironment(1)
	source := activity.Import{}
	previous := activity.ObjectReference{URI: "legacy-page"}
	manifest := activity.ArchiveManifest{URI: "manifest", Total: 100}
	cursor := activity.ArchiveCursor{Manifest: manifest, Offset: 50, Reports: []activity.ObjectReference{previous}}
	migrated := activity.ObjectReference{URI: "migrated-index"}
	env.OnActivity(workflows.ArchiveFinishActivity, mock.Anything, source, []activity.ObjectReference{previous}).
		Return(migrated, nil).Once()
	env.OnActivity(workflows.ArchiveBatchActivity, mock.Anything, source, manifest, 50).
		Return(activity.ArchiveBatch{Entries: []activity.ArchiveEntry{{Error: "invalid"}}, Next: 75}, nil).Once()
	env.OnActivity(workflows.ArchiveReportActivity, mock.Anything,
		mock.MatchedBy(func(batch activity.ArchiveReportBatch) bool {
			return batch.Version == 1 && batch.Previous != nil && *batch.Previous == migrated
		})).Return(activity.ObjectReference{URI: "new-index"}, nil).Once()
	env.ExecuteWorkflow(workflows.ExtractActivities, source, cursor, "unused")

	var continuation *workflow.ContinueAsNewError
	require.ErrorAs(t, env.GetWorkflowError(), &continuation)

	var (
		saved       activity.ArchiveCursor
		savedSource activity.Import
	)
	require.NoError(t, converter.GetDefaultDataConverter().FromPayloads(continuation.Input, &savedSource, &saved))
	require.Equal(t, source, savedSource)
	require.Empty(t, saved.Reports)
	require.NotNil(t, saved.ReportIndex)
	env.AssertExpectations(t)
}
