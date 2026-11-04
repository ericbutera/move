package storage

import (
	"context"

	"github.com/ericbutera/move/internal/integrations/strava/account"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/samber/mo"
)

type authorizationStore struct {
	client *ent.Client
	userID int
	appID  string
}

func (store *authorizationStore) Load(ctx context.Context) (mo.Option[account.Attempt], error) {
	row, err := store.client.StravaUserAuthorization.FindForUser(ctx, store.appID, store.userID)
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
		UserID: store.userID, AppID: store.appID, AuthorizationID: attempt.AuthorizationID,
		StateHash: attempt.StateHash, BrowserHash: attempt.BrowserHash, ExpiresAt: attempt.ExpiresAt,
	})
}

func (store *authorizationStore) Connect(ctx context.Context, connection account.Connection) error {
	err := store.client.StravaConnection.ConnectUser(ctx, ent.StravaConnection{
		UserID: store.userID, AppID: store.appID,
		LinkID: connection.LinkID, ConnectionID: connection.ConnectionID,
		AthleteID: connection.AthleteID, Generation: connection.Generation,
	})
	if err != nil {
		return err
	}

	return store.client.StravaUserAuthorization.CompleteForUser(ctx, store.appID, store.userID)
}
