package stravagateway_test

import (
	"testing"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/stretchr/testify/assert"
)

func TestDeliveryPreservesProviderConfirmedAuthority(t *testing.T) {
	setup := helpers.NewAcceptedGatewayHandler(t, fixtures.GatewayLifecycle()[1])
	setup.Payload.Authority = gatewayv1.EventAuthority_EVENT_AUTHORITY_PROVIDER_CONFIRMED
	_, _ = helpers.DeliverGatewayMessage(t.Context(), setup.Handler, setup.Payload)
	assert.Equal(t, setup.Payload.GetAuthority(), setup.Delivery.Message.GetAuthority())
}
