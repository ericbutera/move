package stravagateway_test

import (
	"testing"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
)

func TestGatewayMessagesMapToOwnerScopedWorkflowCommands(t *testing.T) {
	for _, example := range fixtures.GatewayMessageExamples() {
		t.Run(example.Name, func(t *testing.T) {
			setup := helpers.NewAcceptedGatewayHandler(t, example.Lifecycle)
			payload := fixtures.New(fixtures.DefaultSeed).GatewayMessagePayload(example)
			_, _ = helpers.DeliverGatewayMessage(t.Context(), setup.Handler, payload)
			assert.Equal(t, fixtures.ExpectedGatewayInput(payload, example), setup.Delivery.Input)
		})
	}
}
