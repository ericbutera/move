package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/google/uuid"
)

type ReportService interface {
	Read(context.Context, uuid.UUID, models.ReportRequest) (models.ReportData, error)
	Export(context.Context, uuid.UUID, models.ReportRequest) ([]byte, error)
}

type Reports struct{ service ReportService }

func NewReports(service ReportService) *Reports { return &Reports{service: service} }

func (handler *Reports) Read(ctx context.Context, user identity.Principal, request *models.ReportRequest) (*models.ReportResponse, error) {
	result, err := handler.service.Read(ctx, user.ID, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ReportResponse{CacheControl: "no-store", Body: result}, nil
}

func (handler *Reports) Export(ctx context.Context, user identity.Principal, request *models.ReportRequest) (*models.ReportExportResponse, error) {
	result, err := handler.service.Export(ctx, user.ID, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ReportExportResponse{CacheControl: "no-store", ContentType: "text/csv; charset=utf-8", ContentDisposition: `attachment; filename="move-report.csv"`, Body: result}, nil
}
