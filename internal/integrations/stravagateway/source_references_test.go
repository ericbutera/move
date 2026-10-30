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

func TestDeliveryRetainsReferencesWithoutReadingSources(t *testing.T) {
	setup := helpers.NewGatewayDeliveryHandlerTest(t, fixtures.GatewayLifecycle()[1])
	setup.Payload.Sources = fixtures.New(fixtures.DefaultSeed + 1).GatewaySources()
	setup.Payload.Authority = gatewayv1.EventAuthority_EVENT_AUTHORITY_PROVIDER_CONFIRMED
	setup.ExpectAcceptance()
	response, err := helpers.DeliverGatewayMessage(t.Context(), setup.Handler, setup.Payload)
	require.NoError(t, err)
	assert.Equal(t, gatewayv1.DeliveryDisposition_DELIVERY_DISPOSITION_DEFERRED, response.GetDisposition())
	assert.True(t, proto.Equal(setup.Payload.GetSources(), setup.Delivery.Message.GetSources()))
	setup.Service.AssertNumberOfCalls(t, "AcceptDelivery", 1)
}
