package stravagateway_test

import (
	"testing"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/stretchr/testify/assert"
)

func TestTypedActivityUsesOptionalFieldsInsteadOfParsingProvenance(t *testing.T) {
	setup := helpers.NewAcceptedGatewayHandler(t, fixtures.GatewayLifecycle()[0])
	activity := fixtures.TitleOnlyGatewayActivity(setup.Payload)
	_, _ = setup.Handler.UpsertActivity(t.Context(), &gatewayv1.UpsertActivityRequest{Activity: activity})
	assert.Equal(t, []string{"title"}, setup.Delivery.Input.UpdateFields)
}

func TestDeliveryIdentityIgnoresTransportAttemptNumbers(t *testing.T) {
	setup := helpers.NewAcceptedGatewayHandler(t, fixtures.GatewayLifecycle()[0])
	setup.ExpectAcceptance()
	request := &gatewayv1.UpsertActivityRequest{Activity: fixtures.GatewayActivity(setup.Payload), Attempt: &gatewayv1.DeliveryAttempt{Attempt: 1}}
	_, _ = setup.Handler.UpsertActivity(t.Context(), request)
	first := setup.Delivery.Hash
	request.Attempt.Attempt = 2
	_, _ = setup.Handler.UpsertActivity(t.Context(), request)
	assert.Equal(t, first, setup.Delivery.Hash)
}

func TestTypedDeliveryRetainsUnknownProtobufFields(t *testing.T) {
	setup := helpers.NewAcceptedGatewayHandler(t, fixtures.GatewayLifecycle()[0])
	activity := fixtures.GatewayActivityWithUnknownField(setup.Payload)
	_, _ = setup.Handler.UpsertActivity(t.Context(), &gatewayv1.UpsertActivityRequest{Activity: activity})
	decoded := helpers.DecodeGatewayActivity(setup.Delivery.Payload)
	assert.Equal(t, activity.ProtoReflect().GetUnknown(), decoded.ProtoReflect().GetUnknown())
}

func TestDifferentTypedMessagesHaveDifferentDeliveryIdentities(t *testing.T) {
	setup := helpers.NewAcceptedGatewayHandler(t, fixtures.GatewayLifecycle()[2])
	setup.ExpectAcceptance()
	metadata := fixtures.GatewayContext(setup.Payload)
	id := metadata.GetBinding().GetAthleteId()
	_, _ = setup.Handler.DeleteActivity(t.Context(), &gatewayv1.DeleteActivityRequest{Activity: &gatewayv1.ActivityDeletion{Context: metadata, ActivityId: id}})
	deletion := setup.Delivery.Hash
	_, _ = setup.Handler.Disconnect(t.Context(), &gatewayv1.DisconnectRequest{Connection: &gatewayv1.Disconnection{Context: metadata, AthleteId: id}})
	assert.NotEqual(t, deletion, setup.Delivery.Hash)
}
