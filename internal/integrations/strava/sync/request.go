package stravasync

import (
	"crypto/sha256"
	"encoding/hex"

	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
)

func parseActivityMessage(content proto.Message,
	message *stravav1.DeliveryPayload,
	appID string) (Message,
	error,
) {
	if !validPayload(message) || proto.Size(content) > MaxPayloadBytes {
		return Message{}, ErrInvalid
	}

	binding := message.GetBinding()
	if binding.GetAppId() != appID {
		return Message{}, ErrForbidden
	}

	payload, err := (proto.MarshalOptions{Deterministic: true}).Marshal(content)
	if err != nil {
		return Message{}, ErrInvalid
	}

	typeName := string(content.ProtoReflect().Descriptor().FullName())
	payload = append(append([]byte(typeName), 0), payload...)
	hash := sha256.Sum256(payload)
	incoming := Message{Payload: payload, Hash: hex.EncodeToString(hash[:]), Metadata: message}

	identities := []struct {
		raw    string
		target *uuid.UUID
	}{
		{message.GetDeliveryId(), &incoming.ID},
		{message.GetEventId(), &incoming.EventID},
		{binding.GetOwnerId(), &incoming.UserID},
		{binding.GetLinkId(), &incoming.LinkID},
		{binding.GetConnectionId(), &incoming.ConnectionID},
	}
	for _, identity := range identities {
		value, err := uuid.Parse(identity.raw)
		if err != nil || value == uuid.Nil {
			return Message{}, ErrInvalid
		}

		*identity.target = value
	}

	return incoming, nil
}

func normalizedMessage(metadata *stravav1.DeliveryContext) *stravav1.DeliveryPayload {
	return &stravav1.DeliveryPayload{
		DeliveryId: metadata.GetDeliveryId(), EventId: metadata.GetEventId(), Binding: metadata.GetBinding(),
		ReceivedAt: metadata.GetReceivedAt(), FirstDeliveryAt: metadata.GetFirstDeliveryAt(),
		Authority: metadata.GetAuthority(),
		Event: &stravav1.ProviderEvent{
			OwnerId: metadata.GetBinding().GetAthleteId(), SubscriptionId: metadata.GetSubscriptionId(),
			EventTime: metadata.GetEventTime(), ProviderEventJson: metadata.GetProviderEventJson(),
		},
		Sources: &stravav1.SourceBundle{State: stravav1.CaptureState_CAPTURE_STATE_NOT_REQUIRED},
	}
}

func normalizeActivity(activity *stravav1.ActivityChange) (*stravav1.DeliveryPayload, error) {
	if activity.GetAspect() != stravav1.ProviderAspectType_PROVIDER_ASPECT_TYPE_CREATE &&
		activity.GetAspect() != stravav1.ProviderAspectType_PROVIDER_ASPECT_TYPE_UPDATE {
		return nil, ErrInvalid
	}

	message := normalizedMessage(activity.GetContext())
	message.Operation = stravav1.EventOperation_EVENT_OPERATION_UPSERT_ACTIVITY
	message.Event.ObjectType = stravav1.ProviderObjectType_PROVIDER_OBJECT_TYPE_ACTIVITY
	message.Event.ObjectId = activity.GetActivityId()
	message.Event.AspectType = activity.GetAspect()
	sources := activity.GetSources()

	message.Sources = &stravav1.SourceBundle{CaptureId: sources.GetCaptureId(), State: sources.GetState()}
	for _, item := range []struct {
		source *stravav1.RetainedSource
		kind   stravav1.SourceKind
	}{
		{sources.GetActivity(), stravav1.SourceKind_SOURCE_KIND_ACTIVITY_JSON},
		{sources.GetStreams(), stravav1.SourceKind_SOURCE_KIND_STREAMS_JSON},
		{sources.GetRecording(), stravav1.SourceKind_SOURCE_KIND_ACTIVITY_FILE},
	} {
		if item.source != nil {
			if item.source.GetKind() != item.kind {
				return nil, ErrInvalid
			}

			message.Sources.Sources = append(message.Sources.Sources, item.source)
		}
	}

	return message, nil
}
