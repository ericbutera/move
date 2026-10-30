package stravagateway_test

import (
	"testing"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

// Create, changed-field updates, delete and disconnect keep provider bytes, event identity and normalized routing.
func TestGatewayPreservesMessageIdentityUpdatesAndRouting(t *testing.T) {
	for _, example := range fixtures.GatewayMessageExamples() {
		t.Run(example.Name, func(t *testing.T) {
			setup := helpers.NewGatewayDeliveryHandlerTest(t, example.Lifecycle)
			setup.ExpectAcceptance()

			payload := fixtures.New(fixtures.DefaultSeed).GatewayMessagePayload(example)
			response, err := helpers.DeliverGatewayMessage(t.Context(), setup.Handler, payload)
			require.NoError(t, err)
			assert.True(t, proto.Equal(setup.Acknowledgment, response))
			assert.NotEmpty(t, setup.Delivery.Payload)
			assert.Equal(t, payload.GetEvent().GetProviderEventJson(), setup.Delivery.Message.GetEvent().GetProviderEventJson())
			input := setup.Delivery.Input
			assert.Equal(t, example.Lifecycle.WorkflowOperation, input.Gateway.Operation)
			assert.Equal(t, example.Lifecycle.Revoked, input.AuthorizationRevoked)
			assert.ElementsMatch(t, example.Fields, input.UpdateFields)
			assert.Equal(t, payload.GetEvent().GetObjectId(), input.ObjectID)
			assert.Equal(t, payload.GetEvent().GetSubscriptionId(), input.SubscriptionID)
			assert.Equal(t, payload.GetEvent().GetEventTime().AsTime(), input.Gateway.EventTime)
			assert.Equal(t, payload.GetBinding().GetConnectionGeneration(), input.Gateway.Generation)
		})
	}
}
