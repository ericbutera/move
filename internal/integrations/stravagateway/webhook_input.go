package stravagateway

import (
	integration "github.com/ericbutera/move/internal/integrations/strava"
)

func newWebhookInput(delivery Delivery, fields []string) (integration.WebhookInput, error) {
	event := delivery.Message.GetEvent()

	input := integration.WebhookInput{
		OwnerID: delivery.OwnerID, ConnectionID: delivery.ConnectionID, CommandID: delivery.ID,
		ObjectType: objectTypes()[event.GetObjectType()], ObjectID: event.GetObjectId(),
		Aspect: aspectTypes()[event.GetAspectType()], AthleteID: event.GetOwnerId(),
		SubscriptionID: event.GetSubscriptionId(), EventTime: event.GetEventTime().GetSeconds(),
		UpdateFields: fields, AuthorizationRevoked: event.GetAuthorizationRevoked(),
		Gateway: integration.GatewayEvent{
			EventID: delivery.EventID, LinkID: delivery.LinkID,
			Operation:  operations()[delivery.Message.GetOperation()],
			Generation: delivery.Message.GetBinding().GetConnectionGeneration(),
			EventTime:  event.GetEventTime().AsTime(), ReceivedAt: delivery.Message.GetReceivedAt().AsTime(),
			FirstDeliveredAt: delivery.Message.GetFirstDeliveryAt().AsTime(),
		},
	}
	if err := input.Validate(); err != nil {
		return integration.WebhookInput{}, ErrInvalid
	}

	return input, nil
}
