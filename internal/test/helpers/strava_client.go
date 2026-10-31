package helpers

import (
	"testing"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	"github.com/stretchr/testify/mock"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/mocks"
)

type StravaClientTest struct {
	Remote  *mocks.Client
	Client  *integration.WorkflowClient
	Options []client.StartWorkflowOptions
}

func NewStravaClientTest(tb testing.TB) *StravaClientTest {
	tb.Helper()

	remote := new(mocks.Client)
	remote.Test(tb)
	tb.Cleanup(func() { remote.AssertExpectations(tb) })

	return &StravaClientTest{Remote: remote, Client: integration.NewWorkflowClient(remote, integration.DefaultTaskQueue)}
}

func (setup *StravaClientTest) ExpectStart(name string, input any, times int) {
	setup.Remote.On("ExecuteWorkflow", mock.Anything, mock.Anything, name, input).
		Run(func(args mock.Arguments) {
			options := captured[client.StartWorkflowOptions](args, 1)
			setup.Options = append(setup.Options, options)
		}).
		Return(new(mocks.WorkflowRun), nil).Times(times)
}
