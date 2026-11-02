package workflows_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	sdkactivity "go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
)

func archiveEnvironment() *testsuite.TestWorkflowEnvironment {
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

	return env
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
				Manifest: activity.ArchiveManifest{URI: "manifest", Total: total},
				Result:   activity.ArchiveResult{Total: total, Processed: total - 2},
			}
			batch := activity.ArchiveBatch{Next: total, Done: true, Entries: []activity.ArchiveEntry{
				{Filename: "bad.fit", Error: "Invalid recording"}, {Index: 1, Filename: "good.gpx", Source: &descriptor},
			}}
			env.OnActivity(workflows.ArchiveBatchActivity, mock.Anything, source, cursor.Manifest, 0).Return(batch, nil).Once()
			env.OnWorkflow(workflows.ImportWorkflow, mock.Anything, source).Return("saved-recording", nil).Once()
			env.OnActivity(workflows.ArchiveReportActivity, mock.Anything, mock.Anything).
				Return(activity.ObjectReference{URI: "page"}, nil).Once()
			env.OnActivity(workflows.ArchiveFinishActivity, mock.Anything, source, mock.Anything).
				Return(activity.ObjectReference{URI: "report"}, nil).Once()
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

	env := archiveEnvironment()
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

	env := archiveEnvironment()
	source := activity.Import{RawActivity: "file:///next.gpx"}
	descriptor := activity.Source(source)
	previous := activity.ObjectReference{URI: "previous-results"}
	cursor := activity.ArchiveCursor{
		Offset: 50, Reports: []activity.ObjectReference{previous},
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
	env.OnActivity(workflows.ArchiveReportActivity, mock.Anything, mock.Anything).Return(next, nil).Once()
	env.OnActivity(workflows.ArchiveFinishActivity, mock.Anything, source, []activity.ObjectReference{previous, next}).
		Return(activity.ObjectReference{URI: "report"}, nil).Once()
	env.ExecuteWorkflow(workflows.ExtractActivities, source, cursor, "must-not-extract-again")
	require.NoError(t, env.GetWorkflowError())

	var result activity.ArchiveResult
	require.NoError(t, env.GetWorkflowResult(&result))
	require.Equal(t, 51, result.Processed)
	require.Zero(t, result.Failed)
	env.AssertExpectations(t)
}
