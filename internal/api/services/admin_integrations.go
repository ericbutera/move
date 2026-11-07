package services

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
)

func (service *Admin) Connections(ctx context.Context, request models.AdminConnectionsRequest) (models.AdminConnectionsPage, error) {
	prepared, err := request.Prepare()
	if err != nil {
		return models.AdminConnectionsPage{}, err
	}

	request.ListParams = prepared

	return service.repository.Connections(ctx, request)
}

func (service *Admin) Receipts(ctx context.Context, request models.AdminReceiptsRequest) (models.AdminReceiptsPage, error) {
	prepared, err := request.Prepare()
	if err != nil {
		return models.AdminReceiptsPage{}, err
	}

	request.PageRequest = prepared

	return service.repository.Receipts(ctx, request)
}

func (service *Admin) DisconnectStrava(ctx context.Context, id uuid.UUID) error {
	row, err := service.repository.User(ctx, id)
	if err != nil {
		return err
	}

	return service.strava.Disconnect(ctx, auth.User{
		ID: row.UserID, PID: row.ID.String(), Name: row.Name, Email: row.Email,
		IsAdmin: row.IsAdmin, Disabled: row.Disabled,
	})
}

func (service *Admin) ReceiptExecution(ctx context.Context, id uuid.UUID) (models.AdminReceiptExecution, error) {
	receipt, err := service.repository.Receipt(ctx, id)
	if err != nil {
		return models.AdminReceiptExecution{}, err
	}

	return service.receipts.ReceiptExecution(ctx, receipt.WorkflowID)
}

func (service *Admin) RerunReceipt(ctx context.Context, request models.AdminReceiptRerunRequest) error {
	receipt, err := service.repository.Receipt(ctx, request.ID)
	if err != nil {
		return err
	}

	return service.receipts.RerunReceipt(ctx, receipt, request.Body.RunID)
}
