package strava_test

import (
	"testing"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestDisconnectDefersWithoutCredentialChanges(t *testing.T) {
	env := helpers.StravaWorkflow(t)
	event := fixtures.New(fixtures.DefaultSeed).GatewayWebhook(integration.DisconnectOperation)
	input := integration.DisconnectInput{Scope: event.Scope, AthleteID: event.AthleteID}
	env.ExecuteWorkflow(integration.DisconnectWorkflowName, input)

	var result integration.DisconnectResult

	_ = env.GetWorkflowResult(&result)
	assert.Equal(t, integration.DisconnectResult{DisconnectInput: input, Status: integration.Deferred}, result)
}

func TestWebhookRoutesDeauthorization(t *testing.T) {
	env := helpers.StravaWorkflow(t)
	input := fixtures.New(fixtures.DefaultSeed).GatewayWebhook(integration.DisconnectOperation)
	expected := integration.DisconnectInput{Scope: input.Scope, AthleteID: input.AthleteID}
	env.OnWorkflow(integration.DisconnectWorkflowName, mock.Anything, expected).
		Return(integration.DisconnectResult{DisconnectInput: expected, Status: integration.Deferred}, nil).Once()
	env.ExecuteWorkflow(integration.WebhookWorkflowName, input)
	assert.Equal(t, integration.ChangeResult{
		Scope: input.Scope, Operation: integration.DisconnectOperation,
		Status: integration.Deferred,
	}, helpers.StravaChangeResult(env))
}

func TestWebhookDefersDeauthorizationWithoutActivities(t *testing.T) {
	env := helpers.StravaWorkflow(t)
	input := fixtures.New(fixtures.DefaultSeed).GatewayWebhook(integration.DisconnectOperation)
	env.ExecuteWorkflow(integration.WebhookWorkflowName, input)
	assert.Equal(t, integration.ChangeResult{
		Scope: input.Scope, Operation: integration.DisconnectOperation,
		Status: integration.Deferred,
	}, helpers.StravaChangeResult(env))
}
