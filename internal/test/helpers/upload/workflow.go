package upload

import (
	"testing"

	"github.com/ericbutera/move/internal/uploads"
	"github.com/ericbutera/move/workers/activities/workflows"
	uploadworkflow "github.com/ericbutera/move/workers/activities/workflows/uploads"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
)

func Workflow(tb testing.TB) *testsuite.TestWorkflowEnvironment {
	tb.Helper()

	var suite testsuite.WorkflowTestSuite

	environment := suite.NewTestWorkflowEnvironment()
	recordings := uploads.NewActivityStore("", nil)
	environment.RegisterActivityWithOptions(
		recordings.Prepare, activity.RegisterOptions{Name: uploads.RetainUploadActivity},
	)
	environment.RegisterWorkflowWithOptions(
		workflows.ProcessActivity, workflow.RegisterOptions{Name: workflows.ProcessActivityWorkflowName},
	)
	environment.RegisterWorkflowWithOptions(
		uploadworkflow.UploadActivity, workflow.RegisterOptions{Name: uploadworkflow.UploadActivityWorkflowName},
	)
	tb.Cleanup(func() { environment.AssertExpectations(tb) })

	return environment
}
