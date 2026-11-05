package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

type SegmentService interface {
	EditBuilder(context.Context, uuid.UUID, models.SegmentRequest) (models.SegmentBuilder, error)
	ReplaceRoute(context.Context, uuid.UUID, models.ReplaceSegmentRouteRequest) (segment.SavedSegment, error)
	Builder(context.Context, uuid.UUID, models.SegmentBuilderRequest) (models.SegmentBuilder, error)
	CreateFromActivity(context.Context, uuid.UUID, models.CreateSegmentFromActivityRequest) (segment.SavedSegment, error)
	Rebuild(context.Context, uuid.UUID, uuid.UUID) (segment.SavedSegment, error)
	Upload(context.Context, uuid.UUID, models.SegmentUploadRequest) (segment.SavedSegment, error)
	List(context.Context, uuid.UUID, models.SegmentListRequest) ([]segment.SavedSegment, error)
	Get(context.Context, uuid.UUID, uuid.UUID) (segment.SavedSegment, error)
	Update(context.Context, uuid.UUID, models.UpdateSegmentRequest) (segment.SavedSegment, error)
	Delete(context.Context, uuid.UUID, uuid.UUID) error
}

type Segments struct{ service SegmentService }

func NewSegments(service SegmentService) *Segments { return &Segments{service: service} }

func (handler *Segments) Upload(ctx context.Context, user identity.Principal,
	request *models.SegmentUploadRequest,
) (*models.SegmentResponse, error) {
	saved, err := handler.service.Upload(ctx, user.ID, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.SegmentResponse{CacheControl: "no-store", Body: saved}, nil
}

func (handler *Segments) List(ctx context.Context, user identity.Principal,
	request *models.SegmentListRequest,
) (*models.SegmentListResponse, error) {
	prepared, err := request.Prepare()
	if err != nil {
		return nil, problem.From(err)
	}

	rows, err := handler.service.List(ctx, user.ID, prepared)
	if err != nil {
		return nil, problem.From(err)
	}

	page, err := models.NewSegmentPage(prepared, rows)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.SegmentListResponse{CacheControl: "no-store", Body: page}, nil
}

func (handler *Segments) Get(ctx context.Context, user identity.Principal,
	request *models.SegmentRequest,
) (*models.SegmentResponse, error) {
	saved, err := handler.service.Get(ctx, user.ID, request.ID)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.SegmentResponse{CacheControl: "no-store", Body: saved}, nil
}

func (handler *Segments) Update(ctx context.Context, user identity.Principal,
	request *models.UpdateSegmentRequest,
) (*models.SegmentResponse, error) {
	prepared, err := request.Prepare()
	if err != nil {
		return nil, problem.From(err)
	}

	saved, err := handler.service.Update(ctx, user.ID, prepared)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.SegmentResponse{CacheControl: "no-store", Body: saved}, nil
}

func (handler *Segments) Delete(ctx context.Context, user identity.Principal,
	request *models.SegmentRequest,
) (*models.SegmentDeleteResponse, error) {
	if err := handler.service.Delete(ctx, user.ID, request.ID); err != nil {
		return nil, problem.From(err)
	}

	return &models.SegmentDeleteResponse{CacheControl: "no-store"}, nil
}
