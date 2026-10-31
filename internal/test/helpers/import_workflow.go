package helpers

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/testsuite"
)

func ImportWorkflow(tb testing.TB) *testsuite.TestWorkflowEnvironment {
	tb.Helper()

	var suite testsuite.WorkflowTestSuite

	environment := suite.NewTestWorkflowEnvironment()
	processor := activities.NewProcessor(nil, nil)
	environment.RegisterActivityWithOptions(
		processor.ExtractMetadata, activity.RegisterOptions{Name: activities.ExtractMetadataActivity},
	)
	environment.RegisterActivityWithOptions(
		processor.SaveActivity, activity.RegisterOptions{Name: activities.SaveActivityName},
	)
	tb.Cleanup(func() { environment.AssertExpectations(tb) })

	return environment
}
