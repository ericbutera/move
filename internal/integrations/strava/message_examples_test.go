package strava_test

import (
	"testing"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	sdk "github.com/ericbutera/move/sdk/strava"
	"github.com/stretchr/testify/assert"
)

// Each supported activity or disconnect message preserves its scope and operation while returning deferred.
func TestEveryGatewayMessageRemainsDeferred(t *testing.T) {
	for _, example := range fixtures.GatewayMessageExamples() {
		t.Run(example.Name, func(t *testing.T) {
			env := helpers.StravaWorkflow(t)
			input := fixtures.New(fixtures.DefaultSeed).GatewayWebhook(example.Lifecycle.WorkflowOperation)
			input.UpdateFields = example.Fields

			input.AuthorizationRevoked = example.Lifecycle.Revoked
			if example.Lifecycle.Revoked {
				input.ObjectType = sdk.Athlete
				input.ObjectID = fixtures.StravaAthleteID
				input.Aspect = sdk.Update
			}

			env.ExecuteWorkflow(integration.WebhookWorkflowName, input)
			result := helpers.StravaChangeResult(env)
			assert.Equal(t, fixtures.DeferredGatewayResult(input), result)
		})
	}
}
