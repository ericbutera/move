package strava

import (
	"encoding/json"
	"time"

	consumer "github.com/ericbutera/move/internal/integrations/strava/activities"
	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/samber/lo"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (factory *Factory) ActivityChange() *stravav1.ActivityChange {
	return &stravav1.ActivityChange{
		Context: factory.DeliveryContext(), ActivityId: ActivityID,
		Aspect: stravav1.ProviderAspectType_PROVIDER_ASPECT_TYPE_CREATE,
		Title:  new(PrivateTitle), ActivityType: new("Ride"), Private: new(true),
		Sources: factory.FilesForState(stravav1.CaptureState_CAPTURE_STATE_NO_STREAMS),
	}
}

func (factory *Factory) DeliveryContext() *stravav1.DeliveryContext {
	raw := lo.Must(json.Marshal(map[string]any{
		"object_type": "activity", "object_id": ActivityID, "aspect_type": "create",
		"owner_id": AthleteID, "subscription_id": SubscriptionID, "event_time": Time().Unix(),
		"updates":          map[string]any{"title": PrivateTitle, "type": "Ride", "private": true},
		"additional_field": "synthetic-retained-value",
	}))

	return &stravav1.DeliveryContext{
		DeliveryId: factory.faker.UUID(), EventId: factory.faker.UUID(),
		Binding: &stravav1.AppBinding{
			AppId: AppID, OwnerId: factory.faker.UUID(), LinkId: factory.faker.UUID(),
			ConnectionId: factory.faker.UUID(), AthleteId: AthleteID, ConnectionGeneration: 3,
		},
		SubscriptionId: SubscriptionID, ProviderEventJson: raw,
		EventTime:       timestamppb.New(Time().Add(123456789 * time.Nanosecond)),
		ReceivedAt:      timestamppb.New(Time().Add(456789123 * time.Nanosecond)),
		FirstDeliveryAt: timestamppb.New(Time().Add(987654321 * time.Nanosecond)),
		Authority:       stravav1.EventAuthority_EVENT_AUTHORITY_UNVERIFIED_WEBHOOK,
	}
}

func (factory *Factory) Delivery() consumer.Delivery {
	return lo.Must(consumer.NewDelivery(factory.ActivityChange(), AppID))
}

func Acknowledgment(incoming consumer.Delivery, receipt consumer.Receipt) *stravav1.ActivityDeliveryReceipt {
	return &stravav1.ActivityDeliveryReceipt{
		ReceiptId: receipt.ID.String(), DeliveryId: incoming.ID.String(), EventId: incoming.EventID.String(),
		WorkflowId:  receipt.WorkflowID,
		Disposition: stravav1.DeliveryDisposition_DELIVERY_DISPOSITION_ACCEPTED,
		AcceptedAt:  timestamppb.New(Time()),
	}
}

func ActivityWithUnknownField(activity *stravav1.ActivityChange) *stravav1.ActivityChange {
	activity = proto.CloneOf(activity)
	unknown := protowire.AppendTag(nil, 99, protowire.VarintType)
	activity.ProtoReflect().SetUnknown(protowire.AppendVarint(unknown, 42))

	return activity
}
