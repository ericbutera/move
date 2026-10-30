package account

import (
	"context"

	"github.com/ericbutera/move/internal/account"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/samber/mo"
)

type authorizationStore struct {
	client  *ent.Client
	ownerID int
	appID   string
}

func (store *authorizationStore) Load(ctx context.Context) (mo.Option[account.Attempt], error) {
	row, err := store.client.StravaUserAuthorization.FindForOwner(ctx, store.appID, store.ownerID)
	if ent.IsNotFound(err) {
		return mo.None[account.Attempt](), nil
	}

	if err != nil {
		return mo.None[account.Attempt](), err
	}

	return mo.Some(account.Attempt{
		AuthorizationID: row.AuthorizationID, ExpiresAt: row.ExpiresAt,
		StateHash: row.StateHash, BrowserHash: row.BrowserHash, Completed: row.Completed,
	}), nil
}

func (store *authorizationStore) Save(ctx context.Context, attempt account.Attempt) error {
	return store.client.StravaUserAuthorization.SavePending(ctx, ent.StravaUserAuthorization{
		OwnerID: store.ownerID, AppID: store.appID, AuthorizationID: attempt.AuthorizationID,
		StateHash: attempt.StateHash, BrowserHash: attempt.BrowserHash, ExpiresAt: attempt.ExpiresAt,
	})
}

func (store *authorizationStore) Connect(ctx context.Context, connection account.Connection) error {
	err := store.client.GatewayConnection.ConnectOwner(ctx, ent.GatewayConnection{
		OwnerID: store.ownerID, AppID: store.appID,
		LinkID: connection.LinkID, ConnectionID: connection.ConnectionID,
		AthleteID: connection.AthleteID, Generation: connection.Generation,
	})
	if err != nil {
		return err
	}

	return store.client.StravaUserAuthorization.CompleteForOwner(ctx, store.appID, store.ownerID)
}
