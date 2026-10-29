package strava_test

import (
	"encoding/json"
	"testing"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	"github.com/ericbutera/move/internal/test/fixtures"
	sdk "github.com/ericbutera/move/sdk/strava"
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
	input := fixtures.New(fixtures.DefaultSeed).StravaWebhook(sdk.Create)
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
		_, err := starter.StartWebhook(t.Context(), input)
		require.NoError(t, err)
	}

	require.Len(t, ids, 2)
	assert.Equal(t, ids[0], ids[1])
	upstream.AssertExpectations(t)
}

func TestWebhookInputExcludesProviderUpdates(t *testing.T) {
	factory := fixtures.New(fixtures.DefaultSeed)
	input := integration.NewWebhookInput(factory.StravaScope(), fixtures.StravaWebhookEvent(sdk.Update))
	encoded, err := json.Marshal(input)
	require.NoError(t, err)
	assert.NotContains(t, string(encoded), fixtures.StravaPrivateTitle)
	assert.NotContains(t, string(encoded), "updates")
}
