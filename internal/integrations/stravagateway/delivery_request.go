package stravagateway

import (
	"crypto/sha256"
	"encoding/hex"

	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
)

func parseActivityDelivery(content proto.Message, message *gatewayv1.DeliveryPayload, appID string) (Delivery, error) {
	if !validPayload(message) || proto.Size(content) > MaxPayloadBytes {
		return Delivery{}, ErrInvalid
	}

	binding := message.GetBinding()
	if binding.GetAppId() != appID {
		return Delivery{}, ErrForbidden
	}

	payload, err := (proto.MarshalOptions{Deterministic: true}).Marshal(content)
	if err != nil {
		return Delivery{}, ErrInvalid
	}

	typeName := string(content.ProtoReflect().Descriptor().FullName())
	payload = append(append([]byte(typeName), 0), payload...)
	hash := sha256.Sum256(payload)
	delivery := Delivery{Payload: payload, Hash: hex.EncodeToString(hash[:]), Message: message}

	identities := []struct {
		raw    string
		target *uuid.UUID
	}{
		{message.GetDeliveryId(), &delivery.ID},
		{message.GetEventId(), &delivery.EventID},
		{binding.GetOwnerId(), &delivery.OwnerID},
		{binding.GetLinkId(), &delivery.LinkID},
		{binding.GetConnectionId(), &delivery.ConnectionID},
	}
	for _, identity := range identities {
		value, err := uuid.Parse(identity.raw)
		if err != nil || value == uuid.Nil {
			return Delivery{}, ErrInvalid
		}

		*identity.target = value
	}

	return delivery, nil
}

func normalizedDelivery(metadata *gatewayv1.DeliveryContext) *gatewayv1.DeliveryPayload {
	return &gatewayv1.DeliveryPayload{
		DeliveryId: metadata.GetDeliveryId(), EventId: metadata.GetEventId(), Binding: metadata.GetBinding(),
		ReceivedAt: metadata.GetReceivedAt(), FirstDeliveryAt: metadata.GetFirstDeliveryAt(),
		Authority: metadata.GetAuthority(),
		Event: &gatewayv1.ProviderEvent{
			OwnerId: metadata.GetBinding().GetAthleteId(), SubscriptionId: metadata.GetSubscriptionId(),
			EventTime: metadata.GetEventTime(), ProviderEventJson: metadata.GetProviderEventJson(),
		},
		Sources: &gatewayv1.SourceBundle{State: gatewayv1.CaptureState_CAPTURE_STATE_NOT_REQUIRED},
	}
}

func normalizeActivity(activity *gatewayv1.ActivityChange) (*gatewayv1.DeliveryPayload, []string, error) {
	if activity.GetAspect() != gatewayv1.ProviderAspectType_PROVIDER_ASPECT_TYPE_CREATE &&
		activity.GetAspect() != gatewayv1.ProviderAspectType_PROVIDER_ASPECT_TYPE_UPDATE {
		return nil, nil, ErrInvalid
	}

	message := normalizedDelivery(activity.GetContext())
	message.Operation = gatewayv1.EventOperation_EVENT_OPERATION_UPSERT_ACTIVITY
	message.Event.ObjectType = gatewayv1.ProviderObjectType_PROVIDER_OBJECT_TYPE_ACTIVITY
	message.Event.ObjectId = activity.GetActivityId()
	message.Event.AspectType = activity.GetAspect()
	sources := activity.GetSources()

	message.Sources = &gatewayv1.SourceBundle{CaptureId: sources.GetCaptureId(), State: sources.GetState()}
	for _, item := range []struct {
		source *gatewayv1.RetainedSource
		kind   gatewayv1.SourceKind
	}{
		{sources.GetActivity(), gatewayv1.SourceKind_SOURCE_KIND_ACTIVITY_JSON},
		{sources.GetStreams(), gatewayv1.SourceKind_SOURCE_KIND_STREAMS_JSON},
		{sources.GetRecording(), gatewayv1.SourceKind_SOURCE_KIND_ACTIVITY_FILE},
	} {
		if item.source != nil {
			if item.source.GetKind() != item.kind {
				return nil, nil, ErrInvalid
			}

			message.Sources.Sources = append(message.Sources.Sources, item.source)
		}
	}

	var fields []string
	if activity.Private != nil {
		fields = append(fields, "private")
	}

	if activity.Title != nil {
		fields = append(fields, "title")
	}

	if activity.ActivityType != nil {
		fields = append(fields, "type")
	}

	return message, fields, nil
}
