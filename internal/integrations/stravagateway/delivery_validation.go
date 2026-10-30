package stravagateway

import (
	"encoding/json"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	sdk "github.com/ericbutera/move/sdk/strava"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func objectTypes() map[gatewayv1.ProviderObjectType]sdk.WebhookEventObjectType {
	return map[gatewayv1.ProviderObjectType]sdk.WebhookEventObjectType{
		gatewayv1.ProviderObjectType_PROVIDER_OBJECT_TYPE_ACTIVITY: sdk.Activity,
		gatewayv1.ProviderObjectType_PROVIDER_OBJECT_TYPE_ATHLETE:  sdk.Athlete,
	}
}

func aspectTypes() map[gatewayv1.ProviderAspectType]sdk.WebhookEventAspectType {
	return map[gatewayv1.ProviderAspectType]sdk.WebhookEventAspectType{
		gatewayv1.ProviderAspectType_PROVIDER_ASPECT_TYPE_CREATE: sdk.Create,
		gatewayv1.ProviderAspectType_PROVIDER_ASPECT_TYPE_UPDATE: sdk.Update,
		gatewayv1.ProviderAspectType_PROVIDER_ASPECT_TYPE_DELETE: sdk.Delete,
	}
}

func validPayload(message *gatewayv1.DeliveryPayload) bool {
	binding := message.GetBinding()

	authority := message.GetAuthority()

	_, operationOK := operations()[message.GetOperation()]
	if binding.GetAppId() == "" || binding.GetAthleteId() <= 0 || binding.GetConnectionGeneration() <= 0 ||
		!validTime(message.GetReceivedAt()) || !validTime(message.GetFirstDeliveryAt()) {
		return false
	}

	return (authority == gatewayv1.EventAuthority_EVENT_AUTHORITY_UNVERIFIED_WEBHOOK ||
		authority == gatewayv1.EventAuthority_EVENT_AUTHORITY_PROVIDER_CONFIRMED) &&
		validProviderEvent(message.GetEvent(), binding.GetAthleteId()) &&
		operationOK && validSources(message.GetSources())
}

func validProviderEvent(event *gatewayv1.ProviderEvent, athleteID int64) bool {
	_, objectOK := objectTypes()[event.GetObjectType()]
	_, aspectOK := aspectTypes()[event.GetAspectType()]

	return objectOK && aspectOK && event.GetObjectId() > 0 && event.GetOwnerId() == athleteID &&
		event.GetSubscriptionId() > 0 && json.Valid(event.GetProviderEventJson()) && validTime(event.GetEventTime())
}

func operations() map[gatewayv1.EventOperation]integration.Operation {
	return map[gatewayv1.EventOperation]integration.Operation{
		gatewayv1.EventOperation_EVENT_OPERATION_UPSERT_ACTIVITY: integration.UpsertOperation,
		gatewayv1.EventOperation_EVENT_OPERATION_DELETE_ACTIVITY: integration.DeleteOperation,
		gatewayv1.EventOperation_EVENT_OPERATION_DEAUTHORIZE:     integration.DisconnectOperation,
	}
}

func validTime(value *timestamppb.Timestamp) bool {
	return value != nil && value.IsValid()
}
