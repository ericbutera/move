package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

type SegmentViewService interface {
	Efforts(context.Context, uuid.UUID, models.SegmentEffortsRequest) (models.SegmentEffortPage, error)
	Comparison(context.Context, uuid.UUID, models.SegmentComparisonRequest) (models.SegmentComparison, error)
	Route(context.Context, uuid.UUID, uuid.UUID) ([]segment.Point, error)
}

type SegmentViews struct{ service SegmentViewService }

func NewSegmentViews(service SegmentViewService) *SegmentViews {
	return &SegmentViews{service: service}
}

func (handler *SegmentViews) Efforts(ctx context.Context, user identity.Principal,
	request *models.SegmentEffortsRequest,
) (*models.SegmentEffortsResponse, error) {
	value, err := handler.service.Efforts(ctx, user.ID, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.SegmentEffortsResponse{CacheControl: "no-store", Body: value}, nil
}

func (handler *SegmentViews) Comparison(ctx context.Context, user identity.Principal,
	request *models.SegmentComparisonRequest,
) (*models.SegmentComparisonResponse, error) {
	value, err := handler.service.Comparison(ctx, user.ID, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.SegmentComparisonResponse{CacheControl: "no-store", Body: value}, nil
}

func (handler *SegmentViews) Route(ctx context.Context, user identity.Principal,
	request *models.SegmentRequest,
) (*models.SegmentRouteResponse, error) {
	value, err := handler.service.Route(ctx, user.ID, request.ID)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.SegmentRouteResponse{CacheControl: "no-store", Body: value}, nil
}
