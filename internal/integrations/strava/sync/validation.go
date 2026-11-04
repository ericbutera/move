package stravasync

import (
	"encoding/json"

	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func validPayload(message *stravav1.DeliveryPayload) bool {
	binding := message.GetBinding()

	authority := message.GetAuthority()

	operation := message.GetOperation()
	operationOK := operation == stravav1.EventOperation_EVENT_OPERATION_UPSERT_ACTIVITY ||
		operation == stravav1.EventOperation_EVENT_OPERATION_DELETE_ACTIVITY ||
		operation == stravav1.EventOperation_EVENT_OPERATION_DEAUTHORIZE

	if binding.GetAppId() == "" || binding.GetAthleteId() <= 0 || binding.GetConnectionGeneration() <= 0 ||
		!validTime(message.GetReceivedAt()) || !validTime(message.GetFirstDeliveryAt()) {
		return false
	}

	return (authority == stravav1.EventAuthority_EVENT_AUTHORITY_UNVERIFIED_WEBHOOK ||
		authority == stravav1.EventAuthority_EVENT_AUTHORITY_PROVIDER_CONFIRMED) &&
		validProviderEvent(message.GetEvent(), binding.GetAthleteId()) &&
		operationOK && validSources(message.GetSources())
}

func validProviderEvent(event *stravav1.ProviderEvent, athleteID int64) bool {
	object := event.GetObjectType()
	aspect := event.GetAspectType()
	objectOK := object == stravav1.ProviderObjectType_PROVIDER_OBJECT_TYPE_ACTIVITY ||
		object == stravav1.ProviderObjectType_PROVIDER_OBJECT_TYPE_ATHLETE
	aspectOK := aspect == stravav1.ProviderAspectType_PROVIDER_ASPECT_TYPE_CREATE ||
		aspect == stravav1.ProviderAspectType_PROVIDER_ASPECT_TYPE_UPDATE ||
		aspect == stravav1.ProviderAspectType_PROVIDER_ASPECT_TYPE_DELETE

	return objectOK && aspectOK && event.GetObjectId() > 0 && event.GetOwnerId() == athleteID &&
		event.GetSubscriptionId() > 0 && json.Valid(event.GetProviderEventJson()) && validTime(event.GetEventTime())
}

func validTime(value *timestamppb.Timestamp) bool {
	return value != nil && value.IsValid()
}
