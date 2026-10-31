// Package stravagateway accepts gateway deliveries without processing activity data.
package stravagateway

import (
	"context"
	"errors"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"github.com/samber/mo"
)

const MaxPayloadBytes = 65536

var (
	ErrInvalid   = errors.New("invalid gateway delivery")
	ErrForbidden = errors.New("gateway delivery not authorized")
	ErrBinding   = errors.New("gateway connection binding unavailable or stale")
	ErrCollision = errors.New("gateway delivery identity reused")
)

type Delivery struct {
	ID           uuid.UUID
	EventID      uuid.UUID
	UserID       uuid.UUID
	LinkID       uuid.UUID
	ConnectionID uuid.UUID
	Payload      []byte
	Hash         string
	Message      *gatewayv1.DeliveryPayload
	Input        integration.WebhookInput
}

type Receipt struct {
	ID         uuid.UUID
	DeliveryID uuid.UUID
	Payload    []byte
	Hash       string
	WorkflowID string
	Response   []byte
}

type ReceiptRepository interface {
	Find(context.Context, uuid.UUID) (mo.Option[Receipt], error)
	Create(context.Context, Delivery) (Receipt, error)
	Complete(context.Context, uuid.UUID, []byte) (Receipt, error)
}

type WorkflowSubmitter interface {
	Submit(context.Context, string, integration.WebhookInput) error
}
