package helpers

import (
	"testing"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/uploads"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
)

func UploadWorkflow(tb testing.TB) *testsuite.TestWorkflowEnvironment {
	tb.Helper()

	var suite testsuite.WorkflowTestSuite

	environment := suite.NewTestWorkflowEnvironment()
	recordings := uploads.NewRecordingStore("", nil)
	environment.RegisterActivityWithOptions(recordings.Prepare, activity.RegisterOptions{Name: uploads.PrepareActivity})
	environment.RegisterWorkflowWithOptions(importer.Workflow, workflow.RegisterOptions{Name: importer.WorkflowName})
	environment.RegisterWorkflowWithOptions(uploads.Workflow, workflow.RegisterOptions{Name: uploads.WorkflowName})
	tb.Cleanup(func() { environment.AssertExpectations(tb) })

	return environment
}
