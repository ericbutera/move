// Package users persists OIDC-owned Move profiles through Ent.
package users

import (
	"context"
	"time"

	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/user"
	"github.com/google/uuid"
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
		UnitSystem: string(row.UnitSystem), ID: row.ID, PID: row.Pid.String(), Email: row.Email, Name: row.Name,
		IsAdmin: row.IsAdmin, Disabled: row.Disabled, Verified: true,
	}
}

// SetUnitSystem updates only the authenticated owner's display preference.
func (repository *Repository) SetUnitSystem(ctx context.Context, owner uuid.UUID, units string) (auth.User, error) {
	count, err := repository.client.User.Update().Where(user.PidEQ(owner)).
		SetUnitSystem(user.UnitSystem(units)).Save(ctx)
	if err != nil {
		return auth.User{}, err
	}

	if count == 0 {
		return auth.User{}, auth.ErrUnauthenticated
	}

	row, err := repository.client.User.Query().Where(user.PidEQ(owner)).Only(ctx)
	if err != nil {
		return auth.User{}, err
	}

	return profile(row), nil
}
