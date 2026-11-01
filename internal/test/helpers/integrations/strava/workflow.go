package strava

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	"github.com/ericbutera/move/internal/test/fixtures"
	stravafixtures "github.com/ericbutera/move/internal/test/fixtures/integrations/strava"
	"github.com/stretchr/testify/mock"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
)

type WorkflowTest struct {
	Environment *testsuite.TestWorkflowEnvironment
	Input       workflows.ImportInput
	Result      activities.Result
	Queue       string
}

func NewWorkflowTest(tb testing.TB) *WorkflowTest {
	tb.Helper()

	var suite testsuite.WorkflowTestSuite

	environment := suite.NewTestWorkflowEnvironment()
	fixture := fixtures.New(fixtures.DefaultSeed)
	original := fixture.ActivityFile(stravafixtures.ActivityBytes(false)).ActivityFile
	command := activities.NewCommand(original.UserID, original.ID)
	incoming := stravafixtures.New(fixtures.DefaultSeed).Delivery()
	input := workflows.ImportInput{UserID: original.UserID, DeliveryID: incoming.ID}
	setup := &WorkflowTest{Environment: environment, Input: input, Result: fixture.ImportDecisions()[1].Expected}

	preparation := NewFilePreparerMock(tb)
	preparation.On("PrepareActivityFile", mock.Anything, input).
		Return(activities.ImportInput{Command: command, ActivityFile: original}, nil).Once()
	environment.RegisterActivityWithOptions(preparation.PrepareActivityFile,
		activity.RegisterOptions{Name: workflows.PrepareActivityFile})
	environment.RegisterWorkflowWithOptions(func(
		ctx workflow.Context, _ activities.ImportInput,
	) (activities.Result, error) {
		setup.Queue = workflow.GetInfo(ctx).TaskQueueName

		return setup.Result, nil
	}, workflow.RegisterOptions{Name: activities.WorkflowName})
	environment.ExecuteWorkflow(workflows.ImportActivity, input)

	return setup
}
