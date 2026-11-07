package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
)

func (handler *Admin) ReprocessActivity(ctx context.Context, _ identity.Principal, request *models.AdminRecordRequest) (*models.AcceptedResponse, error) {
	if err := handler.service.ReprocessActivity(ctx, request.ID); err != nil {
		return nil, problem.From(err)
	}

	return accepted(), nil
}

func (handler *Admin) RebuildActivity(ctx context.Context, _ identity.Principal, request *models.AdminRecordRequest) (*models.AcceptedResponse, error) {
	if err := handler.service.RebuildActivity(ctx, request.ID); err != nil {
		return nil, problem.From(err)
	}

	return accepted(), nil
}

func (handler *Admin) DeleteActivity(ctx context.Context, _ identity.Principal, request *models.AdminRecordRequest) (*models.AdminNoContentResponse, error) {
	if err := handler.service.DeleteActivity(ctx, request.ID); err != nil {
		return nil, problem.From(err)
	}

	return &models.AdminNoContentResponse{CacheControl: "no-store"}, nil
}

func (handler *Admin) DisconnectStrava(ctx context.Context, _ identity.Principal, request *models.AdminRecordRequest) (*models.AdminNoContentResponse, error) {
	if err := handler.service.DisconnectStrava(ctx, request.ID); err != nil {
		return nil, problem.From(err)
	}

	return &models.AdminNoContentResponse{CacheControl: "no-store"}, nil
}
