package helpers

import (
	"context"

	consumer "github.com/ericbutera/move/internal/integrations/stravagateway"
	"github.com/ericbutera/move/internal/test/fixtures"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
)

// DeliverGatewayMessage exercises the generated typed handler matching a fixture's operation.
func DeliverGatewayMessage(
	ctx context.Context, handler *consumer.DeliveryHandler, payload *gatewayv1.DeliveryPayload,
) (*gatewayv1.ActivityDeliveryReceipt, error) {
	switch payload.GetOperation() {
	case gatewayv1.EventOperation_EVENT_OPERATION_UPSERT_ACTIVITY:
		response, err := handler.UpsertActivity(ctx, &gatewayv1.UpsertActivityRequest{
			Activity: fixtures.GatewayActivity(payload),
		})

		return response.GetReceipt(), err
	case gatewayv1.EventOperation_EVENT_OPERATION_DELETE_ACTIVITY:
		response, err := handler.DeleteActivity(ctx, &gatewayv1.DeleteActivityRequest{
			Activity: &gatewayv1.ActivityDeletion{
				Context:    fixtures.GatewayContext(payload),
				ActivityId: payload.GetEvent().GetObjectId(),
			},
		})

		return response.GetReceipt(), err
	case gatewayv1.EventOperation_EVENT_OPERATION_DEAUTHORIZE:
		response, err := handler.Disconnect(ctx, &gatewayv1.DisconnectRequest{
			Connection: &gatewayv1.Disconnection{
				Context:   fixtures.GatewayContext(payload),
				AthleteId: payload.GetBinding().GetAthleteId(),
			},
		})

		return response.GetReceipt(), err
	default:
		return nil, consumer.ErrInvalid
	}
}
