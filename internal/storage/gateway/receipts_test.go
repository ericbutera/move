package gateway_test

import (
	"context"
	"testing"
	"time"

	consumer "github.com/ericbutera/move/internal/integrations/stravagateway"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/gatewayconnection"
	"github.com/ericbutera/move/internal/storage/ent/gatewayreceipt"
	"github.com/ericbutera/move/internal/storage/ent/user"
	"github.com/ericbutera/move/internal/storage/gateway"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

func establishBinding(tb testing.TB, client *ent.Client, payload *gatewayv1.DeliveryPayload) {
	tb.Helper()

	binding := payload.GetBinding()
	factory := fixtures.New(fixtures.DefaultSeed)
	fixture := factory.User(fixtures.WithUserPID(uuid.MustParse(binding.GetOwnerId())))
	user, err := client.User.Create().
		SetPid(fixture.Pid).SetOidcIssuer(fixture.OidcIssuer).SetOidcSubject(fixture.OidcSubject).
		SetEmail(fixture.Email).SetName(fixture.Name).Save(tb.Context())
	require.NoError(tb, err)
	_, err = client.GatewayConnection.Create().SetOwnerID(user.ID).
		SetAppID(binding.GetAppId()).SetLinkID(uuid.MustParse(binding.GetLinkId())).
		SetConnectionID(uuid.MustParse(binding.GetConnectionId())).SetAthleteID(binding.GetAthleteId()).
		SetGeneration(binding.GetConnectionGeneration()).Save(tb.Context())
	require.NoError(tb, err)
}

func TestReceiptSurvivesRedelivery(t *testing.T) {
	connection := helpers.Database(t)
	payload := fixtures.New(fixtures.DefaultSeed).GatewayPayload(fixtures.GatewayLifecycle()[3])

	cleanupDelivery(t, connection.Client, payload)
	establishBinding(t, connection.Client, payload)
	encodedActivity, encodeErr := (proto.MarshalOptions{Deterministic: true}).Marshal(&gatewayv1.Disconnection{Context: fixtures.GatewayContext(payload), AthleteId: payload.GetBinding().GetAthleteId()})
	require.NoError(t, encodeErr)

	encodedActivity = append(append([]byte("strava.gateway.v1.Disconnection"), 0), encodedActivity...)
	submitter := helpers.NewGatewayWorkflowSubmitterMock(t)
	now := func() time.Time { return fixtures.StravaTime().Add(123456789 * time.Nanosecond) }
	service := consumer.NewDeliveryService(gateway.NewRepository(connection.Client), submitter, now)
	submitter.On("Submit", mock.Anything, mock.Anything, mock.Anything).Return(nil).Once()

	handler := consumer.NewDeliveryHandler(service, fixtures.GatewayAppID)
	first, err := helpers.DeliverGatewayMessage(t.Context(), handler, payload)
	require.NoError(t, err)
	_, err = connection.Client.GatewayConnection.Delete().
		Where(gatewayconnection.LinkIDEQ(uuid.MustParse(payload.GetBinding().GetLinkId()))).Exec(t.Context())
	require.NoError(t, err)

	reopened := helpers.Database(t)
	service = consumer.NewDeliveryService(gateway.NewRepository(reopened.Client), submitter, time.Now)
	handler = consumer.NewDeliveryHandler(service, fixtures.GatewayAppID)
	second, err := helpers.DeliverGatewayMessage(t.Context(), handler, payload)
	require.NoError(t, err)
	assert.True(t, proto.Equal(first, second))
	assert.Equal(t, now(), second.GetAcceptedAt().AsTime())
	submitter.AssertNumberOfCalls(t, "Submit", 1)
	saved, err := reopened.Client.GatewayReceipt.Query().Where(gatewayreceipt.DeliveryIDEQ(uuid.MustParse(payload.GetDeliveryId()))).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, encodedActivity, saved.Payload)
	assert.NotEmpty(t, saved.Response)
}

func TestGatewayBindingFences(t *testing.T) {
	connection := helpers.Database(t)
	payload := fixtures.New(fixtures.DefaultSeed + 1).GatewayPayload(fixtures.GatewayLifecycle()[0])
	cleanupDelivery(t, connection.Client, payload)
	establishBinding(t, connection.Client, payload)

	submitter := helpers.NewGatewayWorkflowSubmitterMock(t)
	service := consumer.NewDeliveryService(gateway.NewRepository(connection.Client), submitter, time.Now)

	handler := consumer.NewDeliveryHandler(service, fixtures.GatewayAppID)

	for _, example := range []struct {
		name     string
		change   func(*gatewayv1.AppBinding)
		expected error
	}{
		{name: "unknown owner", change: func(binding *gatewayv1.AppBinding) {
			binding.OwnerId = fixtures.New(fixtures.DefaultSeed + 2).StravaScope().OwnerID.String()
		}, expected: consumer.ErrForbidden},
		{name: "stale generation", change: func(binding *gatewayv1.AppBinding) {
			binding.ConnectionGeneration++
		}, expected: consumer.ErrBinding},
	} {
		t.Run(example.name, func(t *testing.T) {
			changed := proto.CloneOf(payload)
			example.change(changed.GetBinding())
			_, err := helpers.DeliverGatewayMessage(t.Context(), handler, changed)
			require.ErrorIs(t, err, example.expected)
		})
	}

	assert.Empty(t, submitter.Calls)
	count, err := connection.Client.GatewayReceipt.Query().
		Where(gatewayreceipt.DeliveryIDEQ(uuid.MustParse(payload.GetDeliveryId()))).Count(t.Context())
	require.NoError(t, err)
	assert.Zero(t, count)
}

func cleanupDelivery(tb testing.TB, client *ent.Client, payload *gatewayv1.DeliveryPayload) {
	tb.Helper()
	tb.Cleanup(func() {
		_, err := client.GatewayReceipt.Delete().Where(gatewayreceipt.DeliveryIDEQ(uuid.MustParse(payload.GetDeliveryId()))).Exec(context.WithoutCancel(tb.Context()))
		require.NoError(tb, err)
		_, err = client.GatewayConnection.Delete().Where(gatewayconnection.LinkIDEQ(uuid.MustParse(payload.GetBinding().GetLinkId()))).Exec(context.WithoutCancel(tb.Context()))
		require.NoError(tb, err)
		_, err = client.User.Delete().Where(user.PidEQ(uuid.MustParse(payload.GetBinding().GetOwnerId()))).Exec(context.WithoutCancel(tb.Context()))
		require.NoError(tb, err)
	})
}
