package strava_test

import (
	"testing"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/mocks"
)

func TestChangeSubmissionUsesConfiguredQueue(t *testing.T) {
	const queue = "test-strava-events"

	input := fixtures.New(fixtures.DefaultSeed).StravaChange(integration.UpsertOperation)
	upstream := new(mocks.Client)
	starter := integration.NewWorkflowClient(upstream, queue)
	upstream.On("ExecuteWorkflow", mock.Anything, mock.MatchedBy(func(options client.StartWorkflowOptions) bool {
		return options.TaskQueue == queue
	}), integration.ChangeWorkflowName, input).Return(new(mocks.WorkflowRun), nil).Once()
	_, err := starter.StartChange(t.Context(), input)
	require.NoError(t, err)
	upstream.AssertExpectations(t)
}

func TestWebhookSubmissionReusesEventIdentity(t *testing.T) {
	assertWebhookRetryIdentity(t, fixtures.New(fixtures.DefaultSeed).GatewayWebhook(integration.UpsertOperation))
}

func TestDeauthorizationSubmissionReusesEventIdentity(t *testing.T) {
	assertWebhookRetryIdentity(t, fixtures.New(fixtures.DefaultSeed).GatewayWebhook(integration.DisconnectOperation))
}

func assertWebhookRetryIdentity(t *testing.T, input integration.WebhookInput) {
	t.Helper()

	upstream := new(mocks.Client)
	starter := integration.NewWorkflowClient(upstream, integration.DefaultTaskQueue)

	var ids []string

	upstream.On("ExecuteWorkflow", mock.Anything, mock.Anything, integration.WebhookWorkflowName, input).
		Run(func(args mock.Arguments) {
			options, ok := args.Get(1).(client.StartWorkflowOptions)
			require.True(t, ok)

			ids = append(ids, options.ID)
		}).Return(new(mocks.WorkflowRun), nil).Twice()

	for range 2 {
		_, err := starter.StartDelivery(t.Context(), input)
		require.NoError(t, err)
	}

	require.Len(t, ids, 2)
	assert.Equal(t, ids[0], ids[1])
	upstream.AssertExpectations(t)
}
