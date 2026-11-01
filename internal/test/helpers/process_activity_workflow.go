package helpers

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	activityworker "github.com/ericbutera/move/workers/activities"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/testsuite"
)

func ProcessActivityWorkflow(tb testing.TB) *testsuite.TestWorkflowEnvironment {
	tb.Helper()

	var suite testsuite.WorkflowTestSuite

	environment := suite.NewTestWorkflowEnvironment()
	processor := activityworker.NewProcessor(nil, nil)
	environment.RegisterActivityWithOptions(
		processor.ParseActivityFile, activity.RegisterOptions{Name: activities.ParseActivityFileActivity},
	)
	environment.RegisterActivityWithOptions(
		processor.SaveActivity, activity.RegisterOptions{Name: activities.SaveActivityName},
	)
	environment.RegisterActivityWithOptions(
		processor.FailImport, activity.RegisterOptions{Name: activities.FailImportActivity},
	)
	tb.Cleanup(func() { environment.AssertExpectations(tb) })

	return environment
}
