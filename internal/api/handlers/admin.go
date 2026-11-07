package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/google/uuid"
)

type AdminService interface {
	Users(context.Context, models.AdminUsersRequest) (models.AdminUsersPage, error)
	User(context.Context, uuid.UUID) (models.AdminUser, error)
	Activities(context.Context, models.AdminActivitiesRequest) (models.AdminActivitiesPage, error)
	Activity(context.Context, uuid.UUID) (models.AdminActivity, error)
	Connections(context.Context, models.AdminConnectionsRequest) (models.AdminConnectionsPage, error)
	Receipts(context.Context, models.AdminReceiptsRequest) (models.AdminReceiptsPage, error)
	ReceiptExecution(context.Context, uuid.UUID) (models.AdminReceiptExecution, error)
	RerunReceipt(context.Context, models.AdminReceiptRerunRequest) error
	Flags(context.Context, models.AdminFlagsRequest) (models.AdminFlagsPage, error)
	UpdateFlag(context.Context, models.AdminFlagRequest) (models.AdminFlag, error)
	UpdateUser(context.Context, uuid.UUID, models.AdminUpdateUserRequest) (models.AdminUser, error)
	ReprocessActivity(context.Context, uuid.UUID) error
	RebuildActivity(context.Context, uuid.UUID) error
	DeleteActivity(context.Context, uuid.UUID) error
	DisconnectStrava(context.Context, uuid.UUID) error
}

type Admin struct{ service AdminService }

func NewAdmin(service AdminService) *Admin { return &Admin{service: service} }

func (handler *Admin) Users(ctx context.Context, _ identity.Principal, request *models.AdminUsersRequest) (*models.AdminUsersResponse, error) {
	result, err := handler.service.Users(ctx, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.AdminUsersResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *Admin) User(ctx context.Context, _ identity.Principal, request *models.AdminRecordRequest) (*models.AdminUserResponse, error) {
	result, err := handler.service.User(ctx, request.ID)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.AdminUserResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *Admin) Activities(ctx context.Context, _ identity.Principal, request *models.AdminActivitiesRequest) (*models.AdminActivitiesResponse, error) {
	result, err := handler.service.Activities(ctx, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.AdminActivitiesResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *Admin) Activity(ctx context.Context, _ identity.Principal, request *models.AdminRecordRequest) (*models.AdminActivityResponse, error) {
	result, err := handler.service.Activity(ctx, request.ID)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.AdminActivityResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *Admin) Connections(ctx context.Context, _ identity.Principal, request *models.AdminConnectionsRequest) (*models.AdminConnectionsResponse, error) {
	result, err := handler.service.Connections(ctx, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.AdminConnectionsResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *Admin) Receipts(ctx context.Context, _ identity.Principal, request *models.AdminReceiptsRequest) (*models.AdminReceiptsResponse, error) {
	result, err := handler.service.Receipts(ctx, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.AdminReceiptsResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *Admin) Flags(ctx context.Context, _ identity.Principal, request *models.AdminFlagsRequest) (*models.AdminFlagsResponse, error) {
	result, err := handler.service.Flags(ctx, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.AdminFlagsResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *Admin) UpdateFlag(ctx context.Context, _ identity.Principal, request *models.AdminFlagRequest) (*models.AdminFlagResponse, error) {
	result, err := handler.service.UpdateFlag(ctx, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.AdminFlagResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *Admin) UpdateUser(ctx context.Context, user identity.Principal, request *models.AdminUpdateUserRequest) (*models.AdminUserResponse, error) {
	result, err := handler.service.UpdateUser(ctx, user.ID, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.AdminUserResponse{CacheControl: "no-store", Body: result}, nil
}
