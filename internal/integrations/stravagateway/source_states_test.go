package stravagateway_test

import (
	"testing"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

// Ready, absent-stream, not-required, deferred and failed captures all retain their source state in deferred acceptance.
func TestDeliveryPreservesCaptureStateAndAcknowledgesDeferred(t *testing.T) {
	for _, state := range []gatewayv1.CaptureState{
		gatewayv1.CaptureState_CAPTURE_STATE_READY, gatewayv1.CaptureState_CAPTURE_STATE_NO_STREAMS,
		gatewayv1.CaptureState_CAPTURE_STATE_NOT_REQUIRED, gatewayv1.CaptureState_CAPTURE_STATE_DEFERRED,
		gatewayv1.CaptureState_CAPTURE_STATE_FAILED,
	} {
		t.Run(state.String(), func(t *testing.T) {
			setup := helpers.NewGatewayDeliveryHandlerTest(t, fixtures.GatewayLifecycle()[0])
			setup.ExpectAcceptance()
			setup.Payload.Sources = fixtures.New(fixtures.DefaultSeed).GatewaySourcesForState(state)
			response, err := helpers.DeliverGatewayMessage(t.Context(), setup.Handler, setup.Payload)
			require.NoError(t, err)
			assert.Equal(t, gatewayv1.DeliveryDisposition_DELIVERY_DISPOSITION_DEFERRED, response.GetDisposition())
			assert.True(t, proto.Equal(setup.Payload.GetSources(), setup.Delivery.Message.GetSources()))
		})
	}
}
