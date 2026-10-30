package account

import (
	"context"

	"github.com/ericbutera/move/internal/account"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/gatewayconnection"
	"github.com/ericbutera/move/internal/storage/ent/stravauserauthorization"
	"github.com/samber/mo"
)

type authorizationStore struct {
	client  *ent.Client
	ownerID int
	appID   string
}

func (store *authorizationStore) Load(ctx context.Context) (mo.Option[account.Attempt], error) {
	row, err := store.client.StravaUserAuthorization.Query().Where(
		stravauserauthorization.AppIDEQ(store.appID), stravauserauthorization.OwnerIDEQ(store.ownerID),
	).Only(ctx)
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
	return store.client.StravaUserAuthorization.Create().SetOwnerID(store.ownerID).SetAppID(store.appID).
		SetAuthorizationID(attempt.AuthorizationID).SetStateHash(attempt.StateHash).
		SetBrowserHash(attempt.BrowserHash).SetExpiresAt(attempt.ExpiresAt).SetCompleted(false).
		OnConflictColumns(stravauserauthorization.FieldAppID, stravauserauthorization.FieldOwnerID).
		UpdateNewValues().Exec(ctx)
}

func (store *authorizationStore) Connect(ctx context.Context, connection account.Connection) error {
	err := store.client.GatewayConnection.Create().SetOwnerID(store.ownerID).SetAppID(store.appID).
		SetLinkID(connection.LinkID).SetConnectionID(connection.ConnectionID).
		SetAthleteID(connection.AthleteID).SetGeneration(connection.Generation).SetEnabled(true).
		OnConflictColumns(gatewayconnection.FieldAppID, gatewayconnection.FieldOwnerID).
		UpdateNewValues().Exec(ctx)
	if err != nil {
		return err
	}

	return store.client.StravaUserAuthorization.Update().Where(
		stravauserauthorization.AppIDEQ(store.appID), stravauserauthorization.OwnerIDEQ(store.ownerID),
	).SetCompleted(true).Exec(ctx)
}
