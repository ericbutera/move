package strava_test

import (
	"testing"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
)

func TestDeliveryRetriesReuseTheirEventIdentity(t *testing.T) {
	for _, operation := range []integration.Operation{integration.UpsertOperation, integration.DisconnectOperation} {
		t.Run(string(operation), func(t *testing.T) {
			setup := helpers.NewStravaClientTest(t)
			input := fixtures.New(fixtures.DefaultSeed).GatewayWebhook(operation)
			setup.ExpectStart(integration.WebhookWorkflowName, input, 2)
			_, _ = setup.Client.StartDelivery(t.Context(), input)
			_, _ = setup.Client.StartDelivery(t.Context(), input)
			assert.Equal(t, setup.Options[0].ID, setup.Options[1].ID)
		})
	}
}
