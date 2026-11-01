package activities

import (
	"crypto/sha256"
	"encoding/hex"

	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
)

// NewDelivery validates the provider activity and its delivery binding.
func NewDelivery(activity *stravav1.ActivityChange, appID string) (Delivery, error) {
	if activity.GetActivityId() <= 0 || !validFiles(activity.GetSources()) ||
		(activity.GetAspect() != stravav1.ProviderAspectType_PROVIDER_ASPECT_TYPE_CREATE &&
			activity.GetAspect() != stravav1.ProviderAspectType_PROVIDER_ASPECT_TYPE_UPDATE) {
		return Delivery{}, ErrInvalid
	}

	return parseDelivery(activity, Delivery{
		Context: activity.GetContext(), ActivityID: activity.GetActivityId(), Files: activity.GetSources(),
		Operation: stravav1.EventOperation_EVENT_OPERATION_UPSERT_ACTIVITY,
	}, appID)
}

func parseDelivery(content proto.Message, incoming Delivery, appID string) (Delivery, error) {
	if !validContext(incoming.Context) {
		return Delivery{}, ErrInvalid
	}

	binding := incoming.Context.GetBinding()
	if binding.GetAppId() != appID {
		return Delivery{}, ErrForbidden
	}

	payload, err := (proto.MarshalOptions{Deterministic: true}).Marshal(content)
	if err != nil {
		return Delivery{}, ErrInvalid
	}

	typeName := string(content.ProtoReflect().Descriptor().FullName())

	incoming.Bytes = append(append([]byte(typeName), 0), payload...)
	if len(incoming.Bytes) > MaxPayloadBytes {
		return Delivery{}, ErrInvalid
	}

	digest := sha256.Sum256(incoming.Bytes)
	incoming.Hash = hex.EncodeToString(digest[:])

	identities := []struct {
		raw    string
		target *uuid.UUID
	}{
		{incoming.Context.GetDeliveryId(), &incoming.ID},
		{incoming.Context.GetEventId(), &incoming.EventID},
		{binding.GetOwnerId(), &incoming.UserID},
		{binding.GetLinkId(), &incoming.LinkID},
		{binding.GetConnectionId(), &incoming.ConnectionID},
	}
	for _, identity := range identities {
		value, err := uuid.Parse(identity.raw)
		if err != nil || value == uuid.Nil {
			return Delivery{}, ErrInvalid
		}

		*identity.target = value
	}

	return incoming, nil
}
