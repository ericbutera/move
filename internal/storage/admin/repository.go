// Package admin provides bounded Ent queries for administration screens.
package admin

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/user"
	"github.com/google/uuid"
)

type Repository struct {
	client *ent.Client
	appID  string
}

func NewRepository(client *ent.Client, appID string) *Repository {
	return &Repository{client: client, appID: appID}
}

func userRecord(row *ent.User) models.AdminUser {
	return models.AdminUser{
		ID: row.Pid, UserID: row.ID, Name: row.Name, Email: row.Email,
		IsAdmin: row.IsAdmin, Disabled: row.Disabled,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func (repository *Repository) User(ctx context.Context, id uuid.UUID) (models.AdminUser, error) {
	row, err := repository.client.User.Query().Where(user.PidEQ(id)).Only(ctx)

	if ent.IsNotFound(err) {
		return models.AdminUser{}, models.ErrAdminNotFound
	}

	if err != nil {
		return models.AdminUser{}, err
	}

	return userRecord(row), nil
}

func (repository *Repository) Users(ctx context.Context, request models.AdminUsersRequest) (models.AdminUsersPage, error) {
	query := repository.client.User.Query()

	if request.Q != "" {
		if id, parseErr := uuid.Parse(request.Q); parseErr == nil {
			query.Where(user.PidEQ(id))
		} else {
			query.Where(user.Or(user.NameContainsFold(request.Q), user.EmailContainsFold(request.Q)))
		}
	}

	if request.Disabled != "" {
		query.Where(user.DisabledEQ(request.Disabled == "true"))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return models.AdminUsersPage{}, err
	}

	rows, err := query.Order(ent.Desc(user.FieldCreatedAt), ent.Desc(user.FieldID)).
		Offset(request.Offset()).Limit(request.PerPage).All(ctx)
	if err != nil {
		return models.AdminUsersPage{}, err
	}

	result := models.AdminUsersPage{Users: make([]models.AdminUser, 0, len(rows)), Pagination: models.NewPagination(request.PageRequest, total)}

	for _, row := range rows {
		result.Users = append(result.Users, userRecord(row))
	}

	return result, nil
}

func (repository *Repository) UpdateUser(ctx context.Context, request models.AdminUpdateUserRequest) (models.AdminUser, error) {
	count, err := repository.client.User.Update().Where(user.PidEQ(request.ID)).
		SetIsAdmin(request.Body.IsAdmin).SetDisabled(request.Body.Disabled).Save(ctx)
	if err != nil {
		return models.AdminUser{}, err
	}

	if count == 0 {
		return models.AdminUser{}, models.ErrAdminNotFound
	}

	return repository.User(ctx, request.ID)
}
