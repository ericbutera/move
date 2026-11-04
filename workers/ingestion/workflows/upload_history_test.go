package workflows_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	sdkactivity "go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
)

func recordUploadOutcome(context.Context, activity.UploadOutcome) error  { return nil }
func importedActivity(workflow.Context, activity.Import) (string, error) { return "recording", nil }

func TestManualWorkflowPersistsCompletionAndFailureReceipts(t *testing.T) {
	t.Parallel()

	for _, failed := range []bool{false, true} {
		t.Run(map[bool]string{false: "completed", true: "failed"}[failed], func(t *testing.T) {
			t.Parallel()

			var suite testsuite.WorkflowTestSuite

			env := suite.NewTestWorkflowEnvironment()

			id := uuid.New()

			source := activity.Import{UserID: uuid.New(), SHA256: "source"}

			env.SetStartWorkflowOptions(client.StartWorkflowOptions{ID: id.String()})
			env.RegisterWorkflowWithOptions(workflows.FinalizeImport,
				workflow.RegisterOptions{Name: workflows.FinalizeImportWorkflow})

			env.RegisterActivityWithOptions(recordUploadOutcome,
				sdkactivity.RegisterOptions{Name: workflows.RecordUploadOutcome})
			env.RegisterWorkflowWithOptions(importedActivity, workflow.RegisterOptions{Name: workflows.ImportWorkflow})

			if !failed {
				env.OnWorkflow(workflows.FinalizeImportWorkflow, mock.Anything, source.UserID).Return(nil).Once()
			}

			env.OnActivity(workflows.RecordUploadOutcome,
				mock.Anything,
				mock.MatchedBy(func(outcome activity.UploadOutcome) bool {
					return outcome.ID == id &&
						outcome.Status == "processing"
				})).Return(nil).Once()

			var childErr error

			if failed {
				childErr = temporal.NewNonRetryableApplicationError("invalid", "InvalidRecording", nil)
			}

			env.OnWorkflow(workflows.ImportWorkflow, mock.Anything, source).Return("recording", childErr).Once()
			env.OnActivity(workflows.RecordUploadOutcome,
				mock.Anything,
				mock.MatchedBy(func(outcome activity.UploadOutcome) bool {
					if failed {
						return outcome.Status == "failed" && outcome.Message != nil && outcome.ActivityID == nil
					}

					return outcome.Status == "completed" &&
						outcome.ActivityID != nil &&
						*outcome.ActivityID == activity.ID(source.UserID,
							source.SHA256)
				})).Return(nil).Once()
			env.ExecuteWorkflow(workflows.ManualUpload, source)

			if failed {
				require.Error(t, env.GetWorkflowError())
			} else {
				require.NoError(t, env.GetWorkflowError())
			}

			env.AssertExpectations(t)
		})
	}
}

func TestManualUploadRejectsMissingReceiptIdentityBeforeStartingImport(t *testing.T) {
	t.Parallel()

	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()
	env.SetStartWorkflowOptions(client.StartWorkflowOptions{ID: "untracked-upload"})
	env.RegisterActivityWithOptions(recordUploadOutcome,
		sdkactivity.RegisterOptions{Name: workflows.RecordUploadOutcome})
	env.RegisterWorkflowWithOptions(importedActivity,
		workflow.RegisterOptions{Name: workflows.ImportWorkflow})
	env.ExecuteWorkflow(workflows.ManualUpload, activity.Import{UserID: uuid.New()})

	var failure *temporal.ApplicationError

	require.ErrorAs(t, env.GetWorkflowError(), &failure)
	require.Equal(t, "InvalidUploadReceipt", failure.Type())
	require.True(t, failure.NonRetryable())
	env.AssertNotCalled(t, workflows.RecordUploadOutcome, mock.Anything, mock.Anything)
	env.AssertNotCalled(t, workflows.ImportWorkflow, mock.Anything, mock.Anything)
}
