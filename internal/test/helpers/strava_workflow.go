package helpers

import (
	"testing"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	"github.com/ericbutera/move/internal/test/fixtures"
	"go.temporal.io/sdk/testsuite"
)

func StravaWorkflow(tb testing.TB) *testsuite.TestWorkflowEnvironment {
	tb.Helper()

	suite := new(testsuite.WorkflowTestSuite)
	env := suite.NewTestWorkflowEnvironment()
	env.SetStartTime(fixtures.StravaTime())
	integration.Register(env)
	tb.Cleanup(func() { env.AssertExpectations(tb) })

	return env
}

func StravaChangeResult(env *testsuite.TestWorkflowEnvironment) integration.ChangeResult {
	var result integration.ChangeResult

	_ = env.GetWorkflowResult(&result)

	return result
}
