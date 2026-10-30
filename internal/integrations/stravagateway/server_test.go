package stravagateway_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestAuthenticatedDeliveryReturnsDeferredReceipt(t *testing.T) {
	setup := helpers.NewGatewayDeliveryHandlerTest(t, fixtures.GatewayLifecycle()[0])
	setup.ExpectAcceptance()
	client := helpers.GatewayDeliveryClient(t, setup.Handler, fixtures.GatewayPrincipal)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	response, err := client.UpsertActivity(ctx, &gatewayv1.UpsertActivityRequest{Activity: fixtures.GatewayActivity(setup.Payload)})
	require.NoError(t, err)
	assert.Equal(t, setup.Payload.GetDeliveryId(), response.GetReceipt().GetDeliveryId())
	assert.Equal(t, gatewayv1.DeliveryDisposition_DELIVERY_DISPOSITION_DEFERRED, response.GetReceipt().GetDisposition())
}

// Trusting a CA alone would permit another app's certificate to deliver owner events.
func TestDeliveryRequiresGatewayURIPrincipal(t *testing.T) {
	setup := helpers.NewGatewayDeliveryHandlerTest(t, fixtures.GatewayLifecycle()[0])
	client := helpers.GatewayDeliveryClient(t, setup.Handler, "spiffe://example.test/another-app")

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	_, err := client.UpsertActivity(ctx, &gatewayv1.UpsertActivityRequest{Activity: fixtures.GatewayActivity(setup.Payload)})
	require.Error(t, err)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
	assert.Empty(t, setup.Service.Calls)
}

func TestDeliveryEnforcesConfiguredApp(t *testing.T) {
	setup := helpers.NewGatewayDeliveryHandlerTest(t, fixtures.GatewayLifecycle()[0])
	client := helpers.GatewayDeliveryClient(t, setup.Handler, fixtures.GatewayPrincipal)
	setup.Payload.Binding.AppId = "another-synthetic-app"

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	_, err := client.UpsertActivity(ctx, &gatewayv1.UpsertActivityRequest{Activity: fixtures.GatewayActivity(setup.Payload)})
	require.Error(t, err)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
	assert.Empty(t, setup.Service.Calls)
}
