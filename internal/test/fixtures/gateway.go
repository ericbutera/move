package fixtures

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	"github.com/ericbutera/move/internal/storage/ent"
	sdk "github.com/ericbutera/move/sdk/strava"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	GatewayAppID      = "synthetic-app"
	GatewayPrincipal  = "spiffe://example.test/strava-gateway"
	GatewayServerName = "receiver.example.test"
)

type GatewayCase struct {
	WorkflowOperation integration.Operation
	Name              string
	Object            gatewayv1.ProviderObjectType
	Aspect            gatewayv1.ProviderAspectType
	Operation         gatewayv1.EventOperation
	Revoked           bool
}

func GatewayLifecycle() []GatewayCase {
	return []GatewayCase{
		{
			Name: "create", Object: gatewayv1.ProviderObjectType_PROVIDER_OBJECT_TYPE_ACTIVITY,
			Aspect:    gatewayv1.ProviderAspectType_PROVIDER_ASPECT_TYPE_CREATE,
			Operation: gatewayv1.EventOperation_EVENT_OPERATION_UPSERT_ACTIVITY, WorkflowOperation: integration.UpsertOperation,
		},
		{
			Name: "update", Object: gatewayv1.ProviderObjectType_PROVIDER_OBJECT_TYPE_ACTIVITY,
			Aspect:    gatewayv1.ProviderAspectType_PROVIDER_ASPECT_TYPE_UPDATE,
			Operation: gatewayv1.EventOperation_EVENT_OPERATION_UPSERT_ACTIVITY, WorkflowOperation: integration.UpsertOperation,
		},
		{
			Name: "delete", Object: gatewayv1.ProviderObjectType_PROVIDER_OBJECT_TYPE_ACTIVITY,
			Aspect:    gatewayv1.ProviderAspectType_PROVIDER_ASPECT_TYPE_DELETE,
			Operation: gatewayv1.EventOperation_EVENT_OPERATION_DELETE_ACTIVITY, WorkflowOperation: integration.DeleteOperation,
		},
		{
			Name: "deauthorize", Object: gatewayv1.ProviderObjectType_PROVIDER_OBJECT_TYPE_ATHLETE,
			Aspect:            gatewayv1.ProviderAspectType_PROVIDER_ASPECT_TYPE_UPDATE,
			Operation:         gatewayv1.EventOperation_EVENT_OPERATION_DEAUTHORIZE,
			WorkflowOperation: integration.DisconnectOperation, Revoked: true,
		},
	}
}

func (factory *Factory) GatewayPayload(example GatewayCase) *gatewayv1.DeliveryPayload {
	scope := factory.StravaScope()
	objectID := StravaActivityID
	updates := map[string]any{"title": StravaPrivateTitle, "type": "Ride", "private": true}

	state := gatewayv1.CaptureState_CAPTURE_STATE_DEFERRED
	if example.Operation != gatewayv1.EventOperation_EVENT_OPERATION_UPSERT_ACTIVITY {
		state = gatewayv1.CaptureState_CAPTURE_STATE_NOT_REQUIRED
	}

	if example.Revoked {
		objectID = StravaAthleteID
		updates = map[string]any{"authorized": "false"}
	}

	objectType := sdk.Activity
	if example.Object == gatewayv1.ProviderObjectType_PROVIDER_OBJECT_TYPE_ATHLETE {
		objectType = sdk.Athlete
	}

	aspect := map[gatewayv1.ProviderAspectType]sdk.WebhookEventAspectType{
		gatewayv1.ProviderAspectType_PROVIDER_ASPECT_TYPE_CREATE: sdk.Create,
		gatewayv1.ProviderAspectType_PROVIDER_ASPECT_TYPE_UPDATE: sdk.Update,
		gatewayv1.ProviderAspectType_PROVIDER_ASPECT_TYPE_DELETE: sdk.Delete,
	}[example.Aspect]
	raw := lo.Must(json.Marshal(map[string]any{
		"object_type": objectType, "object_id": objectID,
		"aspect_type": aspect, "owner_id": StravaAthleteID, "subscription_id": StravaSubscriptionID,
		"event_time": StravaTime().Unix(), "updates": updates, "additional_field": "synthetic-retained-value",
	}))

	return &gatewayv1.DeliveryPayload{
		DeliveryId: scope.CommandID.String(), EventId: factory.faker.UUID(),
		Binding: &gatewayv1.AppBinding{
			AppId: GatewayAppID, OwnerId: scope.OwnerID.String(), LinkId: factory.faker.UUID(),
			ConnectionId: scope.ConnectionID.String(), AthleteId: StravaAthleteID, ConnectionGeneration: 3,
		},
		Operation: example.Operation,
		Event: &gatewayv1.ProviderEvent{
			ObjectType: example.Object, ObjectId: objectID, AspectType: example.Aspect,
			OwnerId: StravaAthleteID, SubscriptionId: StravaSubscriptionID,
			EventTime:            timestamppb.New(StravaTime().Add(123456789 * time.Nanosecond)),
			AuthorizationRevoked: example.Revoked, ProviderEventJson: raw,
		},
		ReceivedAt:      timestamppb.New(StravaTime().Add(456789123 * time.Nanosecond)),
		FirstDeliveryAt: timestamppb.New(StravaTime().Add(987654321 * time.Nanosecond)),
		Sources:         &gatewayv1.SourceBundle{State: state},
		Authority:       gatewayv1.EventAuthority_EVENT_AUTHORITY_UNVERIFIED_WEBHOOK,
	}
}

func GatewayRequest(payload *gatewayv1.DeliveryPayload) *gatewayv1.DeliverEventRequest {
	encoded := lo.Must(proto.Marshal(payload))
	// Preserve unknown wire fields and original bytes, not a consumer's reserialization.
	encoded = protowire.AppendTag(encoded, 99, protowire.VarintType)
	encoded = protowire.AppendVarint(encoded, 42)
	hash := sha256.Sum256(encoded)

	return &gatewayv1.DeliverEventRequest{
		DeliveryId: payload.GetDeliveryId(), Payload: encoded, PayloadSha256: hex.EncodeToString(hash[:]),
		Attempt: 1, AttemptedAt: timestamppb.New(StravaTime().Add(time.Second)),
	}
}

func WithUserPID(id uuid.UUID) UserOption { return func(user *ent.User) { user.Pid = id } }

// GatewayNormalizedPayload keeps raw metadata independent of the gateway's normalized operation.
func (factory *Factory) GatewayNormalizedPayload(example GatewayCase) *gatewayv1.DeliveryPayload {
	payload := factory.GatewayPayload(GatewayLifecycle()[0])
	payload.Operation = example.Operation

	return payload
}

func (factory *Factory) GatewayWebhook(operation integration.Operation) integration.WebhookInput {
	return integration.WebhookInput{
		Scope: factory.StravaScope(), ObjectType: sdk.Activity, ObjectID: StravaActivityID, Aspect: sdk.Create,
		AthleteID: StravaAthleteID, SubscriptionID: StravaSubscriptionID, EventTime: StravaTime().Unix(),
		Gateway: integration.GatewayEvent{
			Operation: operation, EventID: uuid.MustParse(factory.faker.UUID()),
			LinkID: uuid.MustParse(factory.faker.UUID()), Generation: 3,
			EventTime: StravaTime(), ReceivedAt: StravaTime(), FirstDeliveredAt: StravaTime(),
		},
	}
}
