package helpers

import (
	"testing"

	"github.com/ericbutera/move/internal/importer"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/testsuite"
)

func ImportWorkflow(tb testing.TB) *testsuite.TestWorkflowEnvironment {
	tb.Helper()

	var suite testsuite.WorkflowTestSuite

	environment := suite.NewTestWorkflowEnvironment()
	activities := importer.NewActivities(nil, nil)
	environment.RegisterActivityWithOptions(activities.Extract, activity.RegisterOptions{Name: importer.ExtractActivity})
	environment.RegisterActivityWithOptions(activities.Publish, activity.RegisterOptions{Name: importer.PublishActivity})
	tb.Cleanup(func() { environment.AssertExpectations(tb) })

	return environment
}
