package services

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
)

type AdminRepository interface {
	Users(context.Context, models.AdminUsersRequest) (models.AdminUsersPage, error)
	User(context.Context, uuid.UUID) (models.AdminUser, error)
	UpdateUser(context.Context, models.AdminUpdateUserRequest) (models.AdminUser, error)
	Activities(context.Context, models.AdminActivitiesRequest) (models.AdminActivitiesPage, error)
	Activity(context.Context, uuid.UUID) (models.AdminActivity, error)
	Connections(context.Context, models.AdminConnectionsRequest) (models.AdminConnectionsPage, error)
	Receipts(context.Context, models.AdminReceiptsRequest) (models.AdminReceiptsPage, error)
	Receipt(context.Context, uuid.UUID) (models.AdminReceipt, error)
	Flags(context.Context, models.AdminFlagsRequest) (models.AdminFlagsPage, error)
	UpdateFlag(context.Context, models.AdminFlagRequest) (models.AdminFlag, error)
}

type AdminActivityJobs interface {
	Reprocess(context.Context, uuid.UUID, uuid.UUID) error
	Rebuild(context.Context, uuid.UUID, uuid.UUID) error
	Delete(context.Context, uuid.UUID, uuid.UUID) error
}

type AdminStrava interface {
	Disconnect(context.Context, auth.User) error
}

type AdminReceiptJobs interface {
	ReceiptExecution(context.Context, string) (models.AdminReceiptExecution, error)
	RerunReceipt(context.Context, models.AdminReceipt, uuid.UUID) error
}

type Admin struct {
	repository AdminRepository
	jobs       AdminActivityJobs
	strava     AdminStrava
	receipts   AdminReceiptJobs
}

func NewAdmin(repository AdminRepository, jobs AdminActivityJobs, strava AdminStrava, receipts AdminReceiptJobs) *Admin {
	return &Admin{repository: repository, jobs: jobs, strava: strava, receipts: receipts}
}

func (service *Admin) Users(ctx context.Context, request models.AdminUsersRequest) (models.AdminUsersPage, error) {
	prepared, err := request.Prepare()
	if err != nil {
		return models.AdminUsersPage{}, err
	}

	request.ListParams = prepared

	return service.repository.Users(ctx, request)
}

func (service *Admin) User(ctx context.Context, id uuid.UUID) (models.AdminUser, error) {
	return service.repository.User(ctx, id)
}

func (service *Admin) UpdateUser(ctx context.Context, actor uuid.UUID, request models.AdminUpdateUserRequest) (models.AdminUser, error) {
	if actor == request.ID && (request.Body.Disabled || !request.Body.IsAdmin) {
		return models.AdminUser{}, models.ErrAdminSelfAccess
	}

	return service.repository.UpdateUser(ctx, request)
}

func (service *Admin) Flags(ctx context.Context, request models.AdminFlagsRequest) (models.AdminFlagsPage, error) {
	prepared, err := request.Prepare()
	if err != nil {
		return models.AdminFlagsPage{}, err
	}

	request.ListParams = prepared

	return service.repository.Flags(ctx, request)
}

func (service *Admin) UpdateFlag(ctx context.Context, request models.AdminFlagRequest) (models.AdminFlag, error) {
	return service.repository.UpdateFlag(ctx, request)
}
