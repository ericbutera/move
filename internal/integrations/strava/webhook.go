package strava

import (
	"time"

	sdk "github.com/ericbutera/move/sdk/strava"
	"github.com/google/uuid"
)

type GatewayEvent struct {
	Operation        Operation `json:"operation"`
	EventID          uuid.UUID `json:"event_id"`
	LinkID           uuid.UUID `json:"link_id"`
	Generation       int64     `json:"generation"`
	EventTime        time.Time `json:"event_time"`
	ReceivedAt       time.Time `json:"received_at"`
	FirstDeliveredAt time.Time `json:"first_delivered_at"`
}

// WebhookInput is the single gateway-normalized command plus compact event metadata.
type WebhookInput struct {
	Scope

	ObjectType           sdk.WebhookEventObjectType `json:"object_type"`
	ObjectID             int64                      `json:"object_id"`
	Aspect               sdk.WebhookEventAspectType `json:"aspect"`
	AthleteID            int64                      `json:"athlete_id"`
	SubscriptionID       int64                      `json:"subscription_id"`
	EventTime            int64                      `json:"event_time"`
	UpdateFields         []string                   `json:"update_fields,omitempty"`
	Gateway              GatewayEvent               `json:"gateway"`
	AuthorizationRevoked bool                       `json:"authorization_revoked,omitempty"`
}

func (input WebhookInput) Validate() error {
	if err := input.Scope.Validate(); err != nil {
		return err
	}

	if !input.ObjectType.Valid() || !input.Aspect.Valid() || input.ObjectID <= 0 ||
		input.AthleteID <= 0 || input.SubscriptionID <= 0 || input.EventTime <= 0 {
		return terminal("Valid gateway event metadata is required", invalidInput)
	}

	switch input.Gateway.Operation {
	case UpsertOperation, DeleteOperation, DisconnectOperation:
		return nil
	default:
		return terminal("Unsupported gateway operation", invalidInput)
	}
}
