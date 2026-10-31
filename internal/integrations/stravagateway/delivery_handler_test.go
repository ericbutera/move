package stravagateway_test

import (
	"testing"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/proto"
)

func TestTypedDeliveryReturnsTheSavedReceipt(t *testing.T) {
	for _, example := range fixtures.GatewayLifecycle() {
		t.Run(example.Name, func(t *testing.T) {
			setup := helpers.NewAcceptedGatewayHandler(t, example)
			response, _ := helpers.DeliverGatewayMessage(t.Context(), setup.Handler, setup.Payload)
			assert.True(t, proto.Equal(setup.Acknowledgment, response))
		})
	}
}

func TestTypedDeliveryPreservesItsOriginalProtobufBytes(t *testing.T) {
	setup := helpers.NewAcceptedGatewayHandler(t, fixtures.GatewayLifecycle()[1])
	_, _ = helpers.DeliverGatewayMessage(t.Context(), setup.Handler, setup.Payload)
	assert.Equal(t, fixtures.EncodedGatewayActivity(setup.Payload), setup.Delivery.Payload)
}
