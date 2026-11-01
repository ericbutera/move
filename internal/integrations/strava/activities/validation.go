package activities

import (
	"encoding/json"

	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func validContext(details *stravav1.DeliveryContext) bool {
	binding := details.GetBinding()
	authority := details.GetAuthority()

	return binding.GetAppId() != "" && binding.GetAthleteId() > 0 && binding.GetConnectionGeneration() > 0 &&
		validTime(details.GetReceivedAt()) && validTime(details.GetFirstDeliveryAt()) && validTime(details.GetEventTime()) &&
		details.GetSubscriptionId() > 0 && json.Valid(details.GetProviderEventJson()) &&
		(authority == stravav1.EventAuthority_EVENT_AUTHORITY_UNVERIFIED_WEBHOOK ||
			authority == stravav1.EventAuthority_EVENT_AUTHORITY_PROVIDER_CONFIRMED)
}

func validTime(value *timestamppb.Timestamp) bool {
	return value != nil && value.IsValid()
}
