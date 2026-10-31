package strava_test

import (
	"testing"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
)

func TestCaptureDefersBeforeSourceIO(t *testing.T) {
	env := helpers.StravaWorkflow(t)
	input := fixtures.New(fixtures.DefaultSeed).StravaCapture()
	env.ExecuteWorkflow(integration.CaptureWorkflowName, input)
	result := helpers.StravaChangeResult(env)
	assert.Equal(t, integration.ChangeResult{
		Scope: input.Scope, ActivityID: input.ActivityID, Operation: integration.UpsertOperation,
		Status: integration.Deferred,
	}, result)
}

func TestSyncDefersBeforeListing(t *testing.T) {
	env := helpers.StravaWorkflow(t)
	input := fixtures.New(fixtures.DefaultSeed).StravaSync()
	env.ExecuteWorkflow(integration.SyncWorkflowName, input)

	var result integration.SyncResult

	_ = env.GetWorkflowResult(&result)
	assert.Equal(t, integration.SyncResult{Status: integration.Deferred}, result)
}

func TestChangeDefersAllOperations(t *testing.T) {
	for _, operation := range fixtures.StravaOperations() {
		t.Run(string(operation), func(t *testing.T) {
			env := helpers.StravaWorkflow(t)
			input := fixtures.New(fixtures.DefaultSeed).StravaChange(operation)
			env.ExecuteWorkflow(integration.ChangeWorkflowName, input)
			assert.Equal(t, integration.ChangeResult{ChangeInput: input, Status: integration.Deferred}, helpers.StravaChangeResult(env))
		})
	}
}

func TestWebhookUsesGatewayNormalizedOperation(t *testing.T) {
	for _, example := range fixtures.GatewayLifecycle() {
		t.Run(example.Name, func(t *testing.T) {
			env := helpers.StravaWorkflow(t)
			input := fixtures.New(fixtures.DefaultSeed).GatewayWebhook(example.WorkflowOperation)
			env.ExecuteWorkflow(integration.WebhookWorkflowName, input)
			result := helpers.StravaChangeResult(env)
			assert.Equal(t, fixtures.DeferredGatewayResult(input), result)
		})
	}
}
