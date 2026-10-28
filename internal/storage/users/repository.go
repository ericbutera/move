// Package users persists OIDC-owned Move profiles through Ent.
package users

import (
	"context"
	"time"

	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/user"
)

type Repository struct{ client *ent.Client }

func NewRepository(client *ent.Client) *Repository { return &Repository{client: client} }

func (repository *Repository) Resolve(ctx context.Context, identity auth.Identity) (auth.User, error) {
	id, err := repository.client.User.Create().
		SetOidcIssuer(identity.Issuer).SetOidcSubject(identity.Subject).
		SetEmail(identity.Email).SetName(identity.Name).
		OnConflictColumns(user.FieldOidcIssuer, user.FieldOidcSubject).
		Update(func(update *ent.UserUpsert) {
			update.SetEmail(identity.Email).SetName(identity.Name).SetUpdatedAt(time.Now())
		}).
		ID(ctx)
	if err != nil {
		return auth.User{}, err
	}

	row, err := repository.client.User.Get(ctx, id)
	if err != nil {
		return auth.User{}, err
	}

	return profile(row), nil
}

func (repository *Repository) Find(ctx context.Context, identity auth.Identity) (auth.User, error) {
	row, err := repository.client.User.Query().
		Where(user.OidcIssuerEQ(identity.Issuer), user.OidcSubjectEQ(identity.Subject)).Only(ctx)
	if ent.IsNotFound(err) {
		return auth.User{}, auth.ErrUnauthenticated
	}

	if err != nil {
		return auth.User{}, err
	}

	return profile(row), nil
}

func profile(row *ent.User) auth.User {
	return auth.User{
		ID: row.ID, PID: row.Pid.String(), Email: row.Email, Name: row.Name,
		IsAdmin: row.IsAdmin, Disabled: row.Disabled, Verified: true,
	}
}
