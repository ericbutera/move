package stravagateway_test

import (
	"bytes"
	"testing"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

func TestTypedActivityUsesOptionalFieldsInsteadOfParsingProvenance(t *testing.T) {
	setup := helpers.NewGatewayDeliveryHandlerTest(t, fixtures.GatewayLifecycle()[0])
	setup.ExpectAcceptance()
	activity := fixtures.GatewayActivity(setup.Payload)
	activity.Title = new("")
	activity.ActivityType = nil
	activity.Private = nil
	activity.Context.ProviderEventJson = []byte("{}")
	_, err := setup.Handler.UpsertActivity(t.Context(), &gatewayv1.UpsertActivityRequest{Activity: activity})
	require.NoError(t, err)
	assert.Equal(t, []string{"title"}, setup.Delivery.Input.UpdateFields)
}

func TestTypedDeliveryRetainsUnknownFieldsAndIgnoresTransportAttempts(t *testing.T) {
	setup := helpers.NewGatewayDeliveryHandlerTest(t, fixtures.GatewayLifecycle()[0])
	setup.ExpectAcceptance()
	setup.ExpectAcceptance()
	activity := fixtures.GatewayActivity(setup.Payload)
	unknown := protowire.AppendTag(nil, 99, protowire.VarintType)
	activity.ProtoReflect().SetUnknown(protowire.AppendVarint(unknown, 42))
	request := &gatewayv1.UpsertActivityRequest{Activity: activity, Attempt: &gatewayv1.DeliveryAttempt{Attempt: 1}}
	_, err := setup.Handler.UpsertActivity(t.Context(), request)
	require.NoError(t, err)

	first := setup.Delivery
	request.Attempt.Attempt = 2
	_, err = setup.Handler.UpsertActivity(t.Context(), request)
	require.NoError(t, err)
	assert.Equal(t, first.Payload, setup.Delivery.Payload)
	assert.Equal(t, first.Hash, setup.Delivery.Hash)

	decoded := new(gatewayv1.ActivityChange)
	typeName, encoded, found := bytes.Cut(first.Payload, []byte{0})
	require.True(t, found)
	assert.Equal(t, "strava.gateway.v1.ActivityChange", string(typeName))
	require.NoError(t, proto.Unmarshal(encoded, decoded))
	assert.Equal(t, activity.ProtoReflect().GetUnknown(), decoded.ProtoReflect().GetUnknown())
}

func TestDeliveryIdentityIncludesTypedRPCMessage(t *testing.T) {
	setup := helpers.NewGatewayDeliveryHandlerTest(t, fixtures.GatewayLifecycle()[2])
	setup.ExpectAcceptance()
	setup.ExpectAcceptance()
	metadata := fixtures.GatewayContext(setup.Payload)
	id := metadata.GetBinding().GetAthleteId()
	_, err := setup.Handler.DeleteActivity(t.Context(), &gatewayv1.DeleteActivityRequest{
		Activity: &gatewayv1.ActivityDeletion{Context: metadata, ActivityId: id},
	})
	require.NoError(t, err)

	deletion := setup.Delivery
	_, err = setup.Handler.Disconnect(t.Context(), &gatewayv1.DisconnectRequest{
		Connection: &gatewayv1.Disconnection{Context: metadata, AthleteId: id},
	})
	require.NoError(t, err)
	assert.NotEqual(t, deletion.Payload, setup.Delivery.Payload)
	assert.NotEqual(t, deletion.Hash, setup.Delivery.Hash)
}
