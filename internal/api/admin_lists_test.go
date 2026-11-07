package api_test

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
)

type adminListRepository struct {
	services.AdminRepository

	users       models.AdminUsersRequest
	activities  models.AdminActivitiesRequest
	flags       models.AdminFlagsRequest
	receipts    models.AdminReceiptsRequest
	connections models.AdminConnectionsRequest
}

func (repository *adminListRepository) Users(_ context.Context, request models.AdminUsersRequest) (models.AdminUsersPage, error) {
	repository.users = request

	return models.AdminUsersPage{Users: []models.AdminUser{}}, nil
}

func (repository *adminListRepository) Activities(_ context.Context, request models.AdminActivitiesRequest) (models.AdminActivitiesPage, error) {
	repository.activities = request

	return models.AdminActivitiesPage{Activities: []models.AdminActivity{}}, nil
}

func (repository *adminListRepository) Flags(_ context.Context, request models.AdminFlagsRequest) (models.AdminFlagsPage, error) {
	repository.flags = request

	return models.AdminFlagsPage{Flags: []models.AdminFlag{}}, nil
}

func (repository *adminListRepository) Receipts(_ context.Context, request models.AdminReceiptsRequest) (models.AdminReceiptsPage, error) {
	repository.receipts = request

	return models.AdminReceiptsPage{Receipts: []models.AdminReceipt{}}, nil
}

func (repository *adminListRepository) Connections(_ context.Context, request models.AdminConnectionsRequest) (models.AdminConnectionsPage, error) {
	repository.connections = request

	return models.AdminConnectionsPage{Connections: []models.AdminConnection{}}, nil
}

func (repository *adminListRepository) UpdateFlag(context.Context, models.AdminFlagRequest) (models.AdminFlag, error) {
	return models.AdminFlag{}, models.ErrAdminNotFound
}
