package stravagateway_test

import (
	"testing"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/proto"
)

func TestDeliveryPreservesItsCaptureStateAndSourceReferences(t *testing.T) {
	for _, state := range fixtures.GatewayCaptureStates() {
		t.Run(state.String(), func(t *testing.T) {
			setup := helpers.NewAcceptedGatewayHandler(t, fixtures.GatewayLifecycle()[0])
			setup.Payload.Sources = fixtures.New(fixtures.DefaultSeed).GatewaySourcesForState(state)
			_, _ = helpers.DeliverGatewayMessage(t.Context(), setup.Handler, setup.Payload)
			assert.True(t, proto.Equal(setup.Payload.GetSources(), setup.Delivery.Message.GetSources()))
		})
	}
}
