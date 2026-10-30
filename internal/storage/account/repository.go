// Package account persists browser-bound authorizations and confirmed gateway mappings.
package account

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/account"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/storage/ent"
)

type Repository struct {
	client *ent.Client
	appID  string
}

func NewRepository(client *ent.Client, appID string) *Repository {
	return &Repository{client: client, appID: appID}
}

func (repository *Repository) Current(ctx context.Context, owner auth.User) (account.Status, error) {
	row, err := repository.client.GatewayConnection.FindForOwner(ctx, repository.appID, owner.ID)
	if ent.IsNotFound(err) {
		return account.Status{}, nil
	}

	if err != nil {
		return account.Status{}, err
	}

	if !row.Enabled {
		return account.Status{Disconnecting: true}, nil
	}

	return account.Status{Connection: &account.Connection{
		LinkID: row.LinkID, ConnectionID: row.ConnectionID,
		AthleteID: row.AthleteID, Generation: row.Generation,
	}}, nil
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

	locked, err := tx.User.LockEnabledOwner(ctx, owner.ID)
	if err != nil {
		return err
	}

	if !locked {
		return auth.ErrAccessDenied
	}

	store := &authorizationStore{client: tx.Client(), ownerID: owner.ID, appID: repository.appID}
	if err := operation(store); err != nil {
		return err
	}

	return tx.Commit()
}

func (repository *Repository) Ready(ctx context.Context) error {
	if err := repository.client.GatewayConnection.CheckSchema(ctx); err != nil {
		return err
	}

	return repository.client.StravaUserAuthorization.CheckSchema(ctx)
}
