package services

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

// SegmentViewRepository reads already-published route, effort and comparison data.
type SegmentViewRepository interface {
	Efforts(context.Context, uuid.UUID, models.SegmentEffortsRequest) (models.SegmentEffortPage, error)
	Comparison(context.Context, uuid.UUID, models.SegmentComparisonRequest) (models.SegmentComparison, error)
	Splits(context.Context, uuid.UUID, models.SegmentSplitsRequest) (models.SegmentSplits, error)
	YearlyBests(context.Context, uuid.UUID, models.SegmentYearlyRequest) (models.SegmentYearlyPage, error)
	Progress(context.Context, uuid.UUID, models.SegmentProgressRequest) (models.SegmentProgressPage, error)
	Route(context.Context, uuid.UUID, uuid.UUID) ([]segment.Point, error)
}

type SegmentViews struct{ repository SegmentViewRepository }

func NewSegmentViews(repository SegmentViewRepository) *SegmentViews {
	return &SegmentViews{repository: repository}
}

func (service *SegmentViews) Efforts(ctx context.Context, owner uuid.UUID,
	request models.SegmentEffortsRequest,
) (models.SegmentEffortPage, error) {
	prepared, err := request.Prepare()
	if err != nil {
		return models.SegmentEffortPage{}, err
	}

	return service.repository.Efforts(ctx, owner, prepared)
}

func (service *SegmentViews) Comparison(ctx context.Context, owner uuid.UUID,
	request models.SegmentComparisonRequest,
) (models.SegmentComparison, error) {
	if _, err := request.IDs(); err != nil {
		return models.SegmentComparison{}, err
	}

	return service.repository.Comparison(ctx, owner, request)
}

func (service *SegmentViews) Route(ctx context.Context, owner, id uuid.UUID) ([]segment.Point, error) {
	return service.repository.Route(ctx, owner, id)
}

func (service *SegmentViews) YearlyBests(ctx context.Context, owner uuid.UUID, request models.SegmentYearlyRequest) (models.SegmentYearlyPage, error) {
	prepared, err := request.Prepare()
	if err != nil {
		return models.SegmentYearlyPage{}, err
	}

	return service.repository.YearlyBests(ctx, owner, prepared)
}

func (service *SegmentViews) Splits(ctx context.Context, owner uuid.UUID, request models.SegmentSplitsRequest) (models.SegmentSplits, error) {
	prepared, err := request.Prepare()
	if err != nil {
		return models.SegmentSplits{}, err
	}

	return service.repository.Splits(ctx, owner, prepared)
}

func (service *SegmentViews) Progress(ctx context.Context, owner uuid.UUID, request models.SegmentProgressRequest) (models.SegmentProgressPage, error) {
	prepared, err := request.Prepare()
	if err != nil {
		return models.SegmentProgressPage{}, err
	}

	return service.repository.Progress(ctx, owner, prepared)
}
