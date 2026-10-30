package stravagateway_test

import (
	"encoding/json"
	"testing"

	consumer "github.com/ericbutera/move/internal/integrations/stravagateway"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

func TestTypedDeliveryMapsGatewayOperations(t *testing.T) {
	for _, example := range fixtures.GatewayLifecycle() {
		t.Run(example.Name, func(t *testing.T) {
			setup := helpers.NewGatewayDeliveryHandlerTest(t, example)
			setup.ExpectAcceptance()
			response, err := helpers.DeliverGatewayMessage(t.Context(), setup.Handler, setup.Payload)
			require.NoError(t, err)
			assert.True(t, proto.Equal(setup.Acknowledgment, response))
			input := setup.Delivery.Input
			assert.Equal(t, setup.Payload.GetBinding().GetOwnerId(), input.OwnerID.String())
			assert.Equal(t, setup.Payload.GetBinding().GetConnectionId(), input.ConnectionID.String())
			assert.Equal(t, setup.Payload.GetDeliveryId(), input.CommandID.String())
			assert.Equal(t, example.Revoked, input.AuthorizationRevoked)
			assert.Equal(t, example.WorkflowOperation, input.Gateway.Operation)
			assert.Equal(t, setup.Payload.GetEventId(), setup.Delivery.EventID.String())
			assert.Equal(t, setup.Payload.GetBinding().GetLinkId(), setup.Delivery.LinkID.String())
		})
	}
}

func TestTypedDeliveryPreservesOriginalBytesAndPrecision(t *testing.T) {
	setup := helpers.NewGatewayDeliveryHandlerTest(t, fixtures.GatewayLifecycle()[1])
	setup.ExpectAcceptance()
	_, err := helpers.DeliverGatewayMessage(t.Context(), setup.Handler, setup.Payload)
	require.NoError(t, err)

	encodedActivity, encodeActivityErr := (proto.MarshalOptions{Deterministic: true}).Marshal(fixtures.GatewayActivity(setup.Payload))
	require.NoError(t, encodeActivityErr)

	encodedActivity = append(append([]byte("strava.gateway.v1.ActivityChange"), 0), encodedActivity...)
	assert.Equal(t, encodedActivity, setup.Delivery.Payload)
	assert.Equal(t, setup.Payload.GetEvent().GetProviderEventJson(), setup.Delivery.Message.GetEvent().GetProviderEventJson())
	input := setup.Delivery.Input
	assert.Equal(t, setup.Payload.GetEvent().GetEventTime().AsTime(), input.Gateway.EventTime)
	assert.Equal(t, setup.Payload.GetReceivedAt().AsTime(), input.Gateway.ReceivedAt)
	assert.Equal(t, setup.Payload.GetFirstDeliveryAt().AsTime(), input.Gateway.FirstDeliveredAt)
	assert.Equal(t, []string{"private", "title", "type"}, input.UpdateFields)
	assert.Equal(t, setup.Payload.GetEventId(), input.Gateway.EventID.String())
	encoded, encodeErr := json.Marshal(input)
	require.NoError(t, encodeErr)
	assert.NotContains(t, string(encoded), fixtures.StravaPrivateTitle)
	assert.NotContains(t, string(encoded), "synthetic-retained-value")
}

func TestTypedMethodsSelectWorkflowOperation(t *testing.T) {
	for _, example := range fixtures.GatewayLifecycle() {
		t.Run(example.Name, func(t *testing.T) {
			setup := helpers.NewGatewayDeliveryHandlerTest(t, example)
			setup.ExpectAcceptance()

			payload := fixtures.New(fixtures.DefaultSeed).GatewayNormalizedPayload(example)
			_, err := helpers.DeliverGatewayMessage(t.Context(), setup.Handler, payload)
			require.NoError(t, err)
			assert.Equal(t, example.WorkflowOperation, setup.Delivery.Input.Gateway.Operation)
		})
	}
}

// Invalid or foreign deliveries must never reach the acceptance service.
func TestUpsertActivityRequiresValidDeliveryIdentity(t *testing.T) {
	setup := helpers.NewGatewayDeliveryHandlerTest(t, fixtures.GatewayLifecycle()[0])
	activity := fixtures.GatewayActivity(setup.Payload)
	activity.Context.DeliveryId = "invalid-id"
	_, err := setup.Handler.UpsertActivity(t.Context(), &gatewayv1.UpsertActivityRequest{Activity: activity})
	require.ErrorIs(t, err, consumer.ErrInvalid)
	assert.Empty(t, setup.Service.Calls)
}

func TestUpsertActivityRejectsUnsupportedAspect(t *testing.T) {
	setup := helpers.NewGatewayDeliveryHandlerTest(t, fixtures.GatewayLifecycle()[0])
	activity := fixtures.GatewayActivity(setup.Payload)
	activity.Aspect = gatewayv1.ProviderAspectType_PROVIDER_ASPECT_TYPE_UNSPECIFIED
	_, err := setup.Handler.UpsertActivity(t.Context(), &gatewayv1.UpsertActivityRequest{Activity: activity})
	require.ErrorIs(t, err, consumer.ErrInvalid)
	assert.Empty(t, setup.Service.Calls)
}

// Failed durable acceptance must remain retryable instead of returning a receipt.
func TestTypedDeliveryPropagatesAcceptanceFailure(t *testing.T) {
	setup := helpers.NewGatewayDeliveryHandlerTest(t, fixtures.GatewayLifecycle()[0])
	setup.Service.On("AcceptDelivery", mock.Anything, mock.Anything).
		Return((*gatewayv1.DeliveryReceipt)(nil), errRetryableDelivery).Once()
	response, err := helpers.DeliverGatewayMessage(t.Context(), setup.Handler, setup.Payload)
	require.ErrorIs(t, err, errRetryableDelivery)
	assert.Nil(t, response)
}
