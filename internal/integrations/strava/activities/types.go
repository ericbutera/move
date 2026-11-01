// Package activities accepts Strava activity deliveries for the shared ActivityFile importer.
package activities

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
	ErrInvalid     = errors.New("invalid Strava activity delivery")
	ErrForbidden   = errors.New("strava activity delivery not authorized")
	ErrConnection  = errors.New("strava connection unavailable or stale")
	ErrCollision   = errors.New("strava activity delivery identity reused")
	ErrUnsupported = errors.New("strava ActivityFile is unavailable or the operation is unsupported")
)

// Delivery identifies a provider activity and its ActivityFiles; Bytes preserve the exact typed request.
type Delivery struct {
	ID           uuid.UUID
	EventID      uuid.UUID
	UserID       uuid.UUID
	LinkID       uuid.UUID
	ConnectionID uuid.UUID
	ActivityID   int64
	Operation    stravav1.EventOperation
	Context      *stravav1.DeliveryContext
	Files        *stravav1.ActivitySources
	Bytes        []byte
	Hash         string
}

type Receipt struct {
	UserID     uuid.UUID
	ID         uuid.UUID
	DeliveryID uuid.UUID
	Bytes      []byte
	Hash       string
	WorkflowID string
	Response   []byte
}

type ReceiptRepository interface {
	Find(context.Context, uuid.UUID) (mo.Option[Receipt], error)
	CheckConnection(context.Context, Delivery) error
	Create(context.Context, Delivery) (Receipt, error)
	Acknowledge(context.Context, uuid.UUID, []byte) (Receipt, error)
}

type WorkflowSubmitter interface {
	Submit(context.Context, string, workflows.ImportInput) error
}
