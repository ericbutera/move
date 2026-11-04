package workflows_test

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	sdkactivity "go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
)

const archiveChildWorkflow = "upload.bulk.garmin"

func archiveLifecycleEnvironment() (*testsuite.TestWorkflowEnvironment, activity.Import) {
	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()
	steps := &ingestion.Activities{}

	env.RegisterWorkflowWithOptions(workflows.FinalizeImport,
		workflow.RegisterOptions{Name: workflows.FinalizeImportWorkflow})
	env.RegisterActivityWithOptions(steps.PrepareArchive, sdkactivity.RegisterOptions{Name: workflows.PrepareArchive})
	env.RegisterActivityWithOptions(steps.CleanupArchive, sdkactivity.RegisterOptions{Name: workflows.CleanupArchive})

	source := activity.Import{UserID: uuid.New(), SHA256: strings.Repeat("a", 64), RawActivity: "file:///original.zip"}

	return env, source
}

func archiveChild(workflow.Context, activity.Import, activity.ArchiveWorkspace,
	activity.ArchiveCursor,
) (activity.ArchiveResult, error) {
	return activity.ArchiveResult{Total: 1, Processed: 1, Provider: activity.ProviderGarmin}, nil
}

func TestArchiveLifecycleCleansUpAfterSuccessAndFailure(t *testing.T) {
	t.Parallel()

	for _, failureAt := range []string{"", "prepare", "import"} {
		t.Run("failure="+failureAt, func(t *testing.T) {
			t.Parallel()

			env, source := archiveLifecycleEnvironment()
			env.RegisterWorkflowWithOptions(archiveChild, workflow.RegisterOptions{Name: archiveChildWorkflow})

			var (
				workspace activity.ArchiveWorkspace
				events    []string
			)

			env.OnActivity(workflows.PrepareArchive, mock.Anything, mock.Anything).
				Return(func(_ context.Context, request activity.PrepareArchiveRequest) error {
					workspace = request.Workspace
					require.Len(t, workspace.ID, 64)
					require.Equal(t, source, request.Source)

					events = append(events, "prepare")

					if failureAt == "prepare" {
						return temporal.NewNonRetryableApplicationError("invalid ZIP", "InvalidArchive", nil)
					}

					return nil
				}).Once()

			if failureAt != "prepare" {
				env.OnWorkflow(workflows.FinalizeImportWorkflow, mock.Anything, source.UserID).Return(nil).
					Run(func(mock.Arguments) { events = append(events, "publication") }).Once()
				env.OnWorkflow(archiveChildWorkflow, mock.Anything, source, mock.Anything, activity.ArchiveCursor{}).
					Return(func(_ workflow.Context, _ activity.Import, actual activity.ArchiveWorkspace,
						_ activity.ArchiveCursor,
					) (activity.ArchiveResult, error) {
						require.Equal(t, workspace, actual)

						events = append(events, "import")

						if failureAt == "import" {
							return activity.ArchiveResult{}, temporal.NewNonRetryableApplicationError("bad input", "ArchiveFailed", nil,
								activity.ArchiveResult{Total: 1, Failed: 1})
						}

						return activity.ArchiveResult{Total: 1, Processed: 1}, nil
					}).Once()
			}

			env.OnActivity(workflows.CleanupArchive, mock.Anything, source, mock.Anything).
				Return(func(_ context.Context, _ activity.Import, actual activity.ArchiveWorkspace) error {
					require.Equal(t, workspace, actual)

					events = append(events, "cleanup")

					return nil
				}).Once()
			env.ExecuteWorkflow(workflows.BulkUpload, source, activity.ProviderGarmin)

			if failureAt == "" {
				require.NoError(t, env.GetWorkflowError())
			} else {
				var failure *temporal.ApplicationError
				require.ErrorAs(t, env.GetWorkflowError(), &failure)

				if failureAt == "prepare" {
					require.Equal(t, "InvalidArchive", failure.Type())
				} else {
					require.Equal(t, "ArchiveFailed", failure.Type())

					var result activity.ArchiveResult
					require.NoError(t, failure.Details(&result))
					require.Equal(t, 1, result.Total)
					require.Equal(t, 1, result.Failed)
				}
			}

			expected := []string{"prepare", "import", "publication", "cleanup"}
			if failureAt == "prepare" {
				expected = []string{"prepare", "cleanup"}
			}

			require.Equal(t, expected, events)
			env.AssertExpectations(t)
		})
	}
}

func TestArchiveCancellationWaitsForTheChildThenRunsDisconnectedCleanup(t *testing.T) {
	t.Parallel()

	env, source := archiveLifecycleEnvironment()

	var (
		mutex  sync.Mutex
		events []string
	)

	record := func(event string) {
		mutex.Lock()
		defer mutex.Unlock()

		events = append(events, event)
	}
	waiting := func(ctx workflow.Context, _ activity.Import, _ activity.ArchiveWorkspace,
		_ activity.ArchiveCursor,
	) (activity.ArchiveResult, error) {
		err := workflow.Sleep(ctx, time.Hour)

		record("child finished")

		return activity.ArchiveResult{}, err
	}
	env.RegisterWorkflowWithOptions(waiting, workflow.RegisterOptions{Name: archiveChildWorkflow})
	env.OnActivity(workflows.PrepareArchive, mock.Anything, mock.Anything).Return(nil).Once()
	env.OnActivity(workflows.CleanupArchive, mock.Anything, source, mock.Anything).
		Return(func(context.Context, activity.Import, activity.ArchiveWorkspace) error {
			record("cleanup")

			return nil
		}).Once()
	env.RegisterDelayedCallback(env.CancelWorkflow, time.Second)
	env.ExecuteWorkflow(workflows.BulkUpload, source, activity.ProviderGarmin)
	require.True(t, temporal.IsCanceledError(env.GetWorkflowError()))
	require.Equal(t, []string{"child finished", "cleanup"}, events)
	env.AssertExpectations(t)
}

func TestArchiveCleanupRetriesBeforeTheDAGCompletes(t *testing.T) {
	t.Parallel()

	env, source := archiveLifecycleEnvironment()
	env.RegisterWorkflowWithOptions(archiveChild, workflow.RegisterOptions{Name: archiveChildWorkflow})
	env.OnActivity(workflows.PrepareArchive, mock.Anything, mock.Anything).Return(nil).Once()
	env.OnWorkflow(workflows.FinalizeImportWorkflow, mock.Anything, source.UserID).Return(nil).Once()
	env.OnActivity(workflows.CleanupArchive, mock.Anything, source, mock.Anything).Return(os.ErrPermission).Once()
	env.OnActivity(workflows.CleanupArchive, mock.Anything, source, mock.Anything).Return(nil).Once()
	env.ExecuteWorkflow(workflows.BulkUpload, source, activity.ProviderGarmin)
	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}

func TestArchivePostImportFailuresPreserveSavedCounts(t *testing.T) {
	t.Parallel()

	for _, phase := range []string{"finalization", "cleanup"} {
		t.Run(phase, func(t *testing.T) {
			t.Parallel()

			err := failedArchiveCompletion(t, phase)

			var failure *temporal.ApplicationError
			require.ErrorAs(t, err, &failure)
			require.Equal(t, "ArchiveFailed", failure.Type())
			require.NotEmpty(t, failure.Message())

			var result activity.ArchiveResult
			require.NoError(t, failure.Details(&result))
			require.Equal(t, 1, result.Processed)
		})
	}
}

func failedArchiveCompletion(t *testing.T, phase string) error {
	t.Helper()

	env, source := archiveLifecycleEnvironment()
	env.RegisterWorkflowWithOptions(archiveChild, workflow.RegisterOptions{Name: archiveChildWorkflow})
	env.OnActivity(workflows.PrepareArchive, mock.Anything, mock.Anything).Return(nil).Once()

	failure := temporal.NewNonRetryableApplicationError("unavailable", "Unavailable", nil)

	var publicationErr, cleanupErr error

	if phase == "finalization" {
		publicationErr = failure
	} else {
		cleanupErr = failure
	}

	env.OnWorkflow(workflows.FinalizeImportWorkflow, mock.Anything, source.UserID).Return(publicationErr).Once()
	env.OnActivity(workflows.CleanupArchive, mock.Anything, source, mock.Anything).Return(cleanupErr).Once()
	env.ExecuteWorkflow(workflows.BulkUpload, source, activity.ProviderGarmin)
	env.AssertExpectations(t)

	return env.GetWorkflowError()
}
