package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

type AdminSegmentService interface {
	Regenerate(context.Context, uuid.UUID, models.AdminSegmentRegenerateRequest) (models.AdminSegmentRegenerateResult, error)
	Export(context.Context, models.AdminSegmentExportRequest) (segment.Collection, error)
	Import(context.Context, models.AdminSegmentImportRequest) (models.AdminSegmentImportResult, error)
}
type AdminSegments struct{ service AdminSegmentService }

func NewAdminSegments(service AdminSegmentService) *AdminSegments {
	return &AdminSegments{service: service}
}

func (handler *AdminSegments) Export(ctx context.Context, _ identity.Principal, request *models.AdminSegmentExportRequest) (*models.AdminSegmentExportResponse, error) {
	result, err := handler.service.Export(ctx, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.AdminSegmentExportResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *AdminSegments) Import(ctx context.Context, _ identity.Principal, request *models.AdminSegmentImportRequest) (*models.AdminSegmentImportResponse, error) {
	result, err := handler.service.Import(ctx, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.AdminSegmentImportResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *AdminSegments) Regenerate(ctx context.Context, actor identity.Principal, request *models.AdminSegmentRegenerateRequest) (*models.AdminSegmentRegenerateResponse, error) {
	result, err := handler.service.Regenerate(ctx, actor.ID, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.AdminSegmentRegenerateResponse{CacheControl: "no-store", Body: result}, nil
}
