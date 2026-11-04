// Package stravasync accepts authenticated Strava activity references and queues their import.
package stravasync

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"github.com/samber/mo"
)

const MaxPayloadBytes = 65536

var (
	ErrInvalid     = errors.New("invalid strava sync message")
	ErrForbidden   = errors.New("strava sync message not authorized")
	ErrConnection  = errors.New("strava connection unavailable or stale")
	ErrCollision   = errors.New("strava sync message identity reused")
	ErrUnsupported = errors.New("strava activity data is unavailable or the operation is unsupported")
)

type Message struct {
	ID           uuid.UUID
	EventID      uuid.UUID
	UserID       uuid.UUID
	LinkID       uuid.UUID
	ConnectionID uuid.UUID
	Payload      []byte
	Hash         string
	Metadata     *stravav1.DeliveryPayload
}

type Receipt struct {
	UserID     uuid.UUID
	ID         uuid.UUID
	MessageID  uuid.UUID
	Payload    []byte
	Hash       string
	WorkflowID string
	Response   []byte
}

type ReceiptRepository interface {
	Find(context.Context, uuid.UUID) (mo.Option[Receipt], error)
	Create(context.Context, Message) (Receipt, error)
	Acknowledge(context.Context, uuid.UUID, []byte) (Receipt, error)
}

type WorkflowSubmitter interface {
	Submit(context.Context, string, workflows.ImportInput) error
}
