// Package account binds Strava authorization to the authenticated Move owner and browser.
package account

import (
	"context"
	"errors"
	"time"

	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
	"github.com/samber/mo"
)

var (
	ErrUnavailable   = errors.New("strava connection is not available")
	ErrAuthorization = errors.New("strava authorization expired or does not belong to this browser and account")
	ErrConnected     = errors.New("strava is already connected")
	ErrDisconnecting = errors.New("strava disconnect cleanup must finish before reconnecting")
	ErrGateway       = errors.New("strava connection could not be completed")
)

type Connection struct {
	LinkID       uuid.UUID
	ConnectionID uuid.UUID
	AthleteID    int64
	Generation   int64
}

type Status struct {
	Available     bool
	Connection    *Connection
	Disconnecting bool
}

type Launch struct {
	AuthorizationID string
	StartURL        string
	ExpiresAt       time.Time
}

type Attempt struct {
	Launch

	StateHash   string
	BrowserHash string
	Completed   bool
}

type Callback struct {
	AuthorizationID string
	State           string
	BrowserVerifier string
	CompletionProof string
}

type Gateway interface {
	Connect(context.Context, string, string) (Launch, error)
	Finish(context.Context, string, Callback) (Connection, error)
	Disconnect(context.Context, string) error
}

type AuthorizationStore interface {
	Load(context.Context) (mo.Option[Attempt], error)
	Save(context.Context, Attempt) error
	Connect(context.Context, Connection) error
	Deactivate(context.Context) error
	Disconnecting(context.Context) (bool, error)
	Disconnect(context.Context) error
}

type Repository interface {
	Current(context.Context, auth.User) (Status, error)
	WithOwner(context.Context, auth.User, func(AuthorizationStore) error) error
}
