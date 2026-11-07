package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
)

func (handler *Admin) ReceiptExecution(ctx context.Context, _ identity.Principal,
	request *models.AdminRecordRequest,
) (*models.AdminReceiptExecutionResponse, error) {
	result, err := handler.service.ReceiptExecution(ctx, request.ID)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.AdminReceiptExecutionResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *Admin) RerunReceipt(ctx context.Context, _ identity.Principal,
	request *models.AdminReceiptRerunRequest,
) (*models.AcceptedResponse, error) {
	if err := handler.service.RerunReceipt(ctx, *request); err != nil {
		return nil, problem.From(err)
	}

	return accepted(), nil
}
