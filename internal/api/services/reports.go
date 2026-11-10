package services

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/reports"
	"github.com/google/uuid"
)

type ReportRepository interface {
	Entries(context.Context, uuid.UUID, models.ReportRequest) ([]reports.Entry, error)
}

type Reports struct{ repository ReportRepository }

func NewReports(repository ReportRepository) *Reports { return &Reports{repository: repository} }

func (service *Reports) Read(ctx context.Context, owner uuid.UUID, request models.ReportRequest) (models.ReportData, error) {
	request, group, err := request.Prepare()
	if err != nil {
		return models.ReportData{}, err
	}

	entries, err := service.repository.Entries(ctx, owner, request)
	if err != nil {
		return models.ReportData{}, err
	}

	result, err := reports.Aggregate(entries, group)
	if err != nil {
		return models.ReportData{}, err
	}

	dated := make([]reports.Entry, 0, len(entries))
	for _, entry := range entries {
		if entry.StartedAt != nil {
			_, entry.UTCOffsetSeconds = entry.StartedAt.In(group.Location).Zone()
			dated = append(dated, entry)
		}
	}

	start := min(request.Offset(), len(dated))
	end := min(start+request.PerPage, len(dated))

	return models.ReportData{Result: result, Entries: dated[start:end], Pagination: models.NewPagination(request.PageRequest, len(dated)), TimeBasis: request.TimeBasis, Timezone: request.Timezone, Interval: request.Interval}, nil
}

func (service *Reports) Export(ctx context.Context, owner uuid.UUID, request models.ReportRequest) ([]byte, error) {
	request, group, err := request.Prepare()
	if err != nil {
		return nil, err
	}

	entries, err := service.repository.Entries(ctx, owner, request)
	if err != nil {
		return nil, err
	}

	result, err := reports.Aggregate(entries, group)
	if err != nil {
		return nil, err
	}

	return reports.CSV(entries, result, group)
}
