package fixtures

import (
	integration "github.com/ericbutera/move/internal/integrations/strava"
	sdk "github.com/ericbutera/move/sdk/strava"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

func ExpectedGatewayInput(payload *gatewayv1.DeliveryPayload, example GatewayMessageExample) integration.WebhookInput {
	object, aspect := sdk.Activity, sdk.Create

	switch {
	case example.Lifecycle.Revoked:
		object, aspect = sdk.Athlete, sdk.Update
	case example.Lifecycle.Name == "update":
		aspect = sdk.Update
	case example.Lifecycle.Name == "delete":
		aspect = sdk.Delete
	}

	event, binding := payload.GetEvent(), payload.GetBinding()

	return integration.WebhookInput{
		UserID:       uuid.MustParse(binding.GetOwnerId()),
		ConnectionID: uuid.MustParse(binding.GetConnectionId()),
		CommandID:    uuid.MustParse(payload.GetDeliveryId()),
		ObjectType:   object, ObjectID: event.GetObjectId(), Aspect: aspect,
		AthleteID: event.GetOwnerId(), SubscriptionID: event.GetSubscriptionId(),
		EventTime: event.GetEventTime().GetSeconds(), UpdateFields: example.Fields,
		AuthorizationRevoked: example.Lifecycle.Revoked,
		Gateway: integration.GatewayEvent{
			Operation:        example.Lifecycle.WorkflowOperation,
			EventID:          uuid.MustParse(payload.GetEventId()),
			LinkID:           uuid.MustParse(binding.GetLinkId()),
			Generation:       binding.GetConnectionGeneration(),
			EventTime:        event.GetEventTime().AsTime(),
			ReceivedAt:       payload.GetReceivedAt().AsTime(),
			FirstDeliveredAt: payload.GetFirstDeliveryAt().AsTime(),
		},
	}
}

func EncodedGatewayActivity(payload *gatewayv1.DeliveryPayload) []byte {
	data := lo.Must((proto.MarshalOptions{Deterministic: true}).Marshal(GatewayActivity(payload)))

	return append(append([]byte("strava.gateway.v1.ActivityChange"), 0), data...)
}

func TitleOnlyGatewayActivity(payload *gatewayv1.DeliveryPayload) *gatewayv1.ActivityChange {
	activity := GatewayActivity(payload)
	activity.Title, activity.ActivityType, activity.Private = new(""), nil, nil
	activity.Context.ProviderEventJson = []byte("{}")

	return activity
}

func GatewayActivityWithUnknownField(payload *gatewayv1.DeliveryPayload) *gatewayv1.ActivityChange {
	activity := GatewayActivity(payload)
	unknown := protowire.AppendTag(nil, 99, protowire.VarintType)
	activity.ProtoReflect().SetUnknown(protowire.AppendVarint(unknown, 42))

	return activity
}

func GatewayCaptureStates() []gatewayv1.CaptureState {
	return []gatewayv1.CaptureState{
		gatewayv1.CaptureState_CAPTURE_STATE_READY, gatewayv1.CaptureState_CAPTURE_STATE_NO_STREAMS,
		gatewayv1.CaptureState_CAPTURE_STATE_NOT_REQUIRED, gatewayv1.CaptureState_CAPTURE_STATE_DEFERRED,
		gatewayv1.CaptureState_CAPTURE_STATE_FAILED,
	}
}
