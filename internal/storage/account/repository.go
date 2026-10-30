// Package account persists browser-bound authorizations and confirmed gateway mappings.
package account

import (
	"context"
	"errors"
	"time"

	"github.com/ericbutera/move/internal/account"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/gatewayconnection"
	"github.com/ericbutera/move/internal/storage/ent/user"
	"github.com/samber/mo"
)

type Repository struct {
	client *ent.Client
	appID  string
}

func NewRepository(client *ent.Client, appID string) *Repository {
	return &Repository{client: client, appID: appID}
}

func (repository *Repository) Current(ctx context.Context, owner auth.User) (mo.Option[account.Connection], error) {
	row, err := repository.client.GatewayConnection.Query().Where(
		gatewayconnection.AppIDEQ(repository.appID), gatewayconnection.OwnerIDEQ(owner.ID),
		gatewayconnection.EnabledEQ(true),
	).Only(ctx)
	if ent.IsNotFound(err) {
		return mo.None[account.Connection](), nil
	}

	if err != nil {
		return mo.None[account.Connection](), err
	}

	return mo.Some(account.Connection{
		LinkID: row.LinkID, ConnectionID: row.ConnectionID,
		AthleteID: row.AthleteID, Generation: row.Generation,
	}), nil
}

func (repository *Repository) WithOwner(
	ctx context.Context, owner auth.User, operation func(account.AuthorizationStore) error,
) (result error) {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if result != nil {
			result = errors.Join(result, tx.Rollback())
		}
	}()
	// An ordinary Ent update takes the owner row lock until commit, serializing authorization mutations.
	count, err := tx.User.Update().Where(user.IDEQ(owner.ID), user.DisabledEQ(false)).
		SetUpdatedAt(time.Now()).Save(ctx)
	if err != nil {
		return err
	}

	if count != 1 {
		return auth.ErrAccessDenied
	}

	store := &authorizationStore{client: tx.Client(), ownerID: owner.ID, appID: repository.appID}
	if err := operation(store); err != nil {
		return err
	}

	return tx.Commit()
}

func (repository *Repository) Ready(ctx context.Context) error {
	if _, err := repository.client.GatewayConnection.Query().Limit(1).IDs(ctx); err != nil {
		return err
	}

	_, err := repository.client.StravaUserAuthorization.Query().Limit(1).IDs(ctx)

	return err
}
