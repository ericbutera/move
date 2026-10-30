package strava_test

import (
	"testing"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	"github.com/ericbutera/move/internal/test/fixtures"
	sdk "github.com/ericbutera/move/sdk/strava"
	"github.com/stretchr/testify/assert"
)

// Each supported activity or disconnect message preserves its scope and operation while returning deferred.
func TestEveryGatewayMessageRemainsDeferred(t *testing.T) {
	for _, example := range fixtures.GatewayMessageExamples() {
		t.Run(example.Name, func(t *testing.T) {
			env := workflowEnvironment(t)
			input := fixtures.New(fixtures.DefaultSeed).GatewayWebhook(example.Lifecycle.WorkflowOperation)
			input.UpdateFields = example.Fields

			input.AuthorizationRevoked = example.Lifecycle.Revoked
			if example.Lifecycle.Revoked {
				input.ObjectType = sdk.Athlete
				input.ObjectID = fixtures.StravaAthleteID
				input.Aspect = sdk.Update
			}

			env.ExecuteWorkflow(integration.WebhookWorkflowName, input)
			result := workflowChangeResult(t, env)
			assert.Equal(t, input.Scope, result.Scope)
			assert.Equal(t, example.Lifecycle.WorkflowOperation, result.Operation)
			assert.Equal(t, integration.Deferred, result.Status)
		})
	}
}
