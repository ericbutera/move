package fixtures

import (
	integration "github.com/ericbutera/move/internal/integrations/strava"
	consumer "github.com/ericbutera/move/internal/integrations/stravagateway"
	sdk "github.com/ericbutera/move/sdk/strava"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// GatewayDelivery supplies a validated upsert for application-service tests.
func (factory *Factory) GatewayDelivery() consumer.Delivery {
	message := factory.GatewayPayload(GatewayLifecycle()[0])
	request := GatewayRequest(message)
	binding := message.GetBinding()
	delivery := consumer.Delivery{
		ID: uuid.MustParse(message.GetDeliveryId()), EventID: uuid.MustParse(message.GetEventId()),
		OwnerID: uuid.MustParse(binding.GetOwnerId()), LinkID: uuid.MustParse(binding.GetLinkId()),
		ConnectionID: uuid.MustParse(binding.GetConnectionId()),
		Payload:      request.GetPayload(), Hash: request.GetPayloadSha256(), Message: message,
	}
	delivery.Input = integration.WebhookInput{
		OwnerID: delivery.OwnerID, ConnectionID: delivery.ConnectionID, CommandID: delivery.ID,
		ObjectType: sdk.Activity, ObjectID: StravaActivityID, Aspect: sdk.Create,
		AthleteID: StravaAthleteID, SubscriptionID: StravaSubscriptionID, EventTime: StravaTime().Unix(),
		UpdateFields: []string{"private", "title", "type"},
		Gateway: integration.GatewayEvent{
			Operation: integration.UpsertOperation, EventID: delivery.EventID, LinkID: delivery.LinkID, Generation: 3,
			EventTime: message.GetEvent().GetEventTime().AsTime(), ReceivedAt: message.GetReceivedAt().AsTime(),
			FirstDeliveredAt: message.GetFirstDeliveryAt().AsTime(),
		},
	}

	return delivery
}

func GatewayAcknowledgment(delivery consumer.Delivery, receipt consumer.Receipt) *gatewayv1.DeliveryReceipt {
	return &gatewayv1.DeliveryReceipt{
		ReceiptId: receipt.ID.String(), DeliveryId: delivery.ID.String(), EventId: delivery.EventID.String(),
		PayloadSha256: receipt.Hash, WorkflowId: receipt.WorkflowID,
		Disposition: gatewayv1.DeliveryDisposition_DELIVERY_DISPOSITION_DEFERRED,
		AcceptedAt:  timestamppb.New(StravaTime()),
	}
}
