package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/google/uuid"
)

type MapService interface {
	Rebuild(context.Context, uuid.UUID) error
	Metadata(context.Context, uuid.UUID, models.HeatmapRequest) (models.HeatmapMetadata, error)
	Tile(context.Context, uuid.UUID, models.HeatmapTileRequest) ([]byte, error)
	Image(context.Context, uuid.UUID, models.ActivityImageRequest) ([]byte, error)
}

type Maps struct{ service MapService }

func NewMaps(service MapService) *Maps { return &Maps{service: service} }

func (handler *Maps) Metadata(ctx context.Context, user identity.Principal, request *models.HeatmapRequest,
) (*models.HeatmapResponse, error) {
	value, err := handler.service.Metadata(ctx, user.ID, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.HeatmapResponse{CacheControl: "no-store", Body: value}, nil
}

func (handler *Maps) Tile(ctx context.Context, user identity.Principal, request *models.HeatmapTileRequest,
) (*models.ImageResponse, error) {
	value, err := handler.service.Tile(ctx, user.ID, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return imageResponse(value), nil
}

func (handler *Maps) Image(ctx context.Context, user identity.Principal, request *models.ActivityImageRequest,
) (*models.ImageResponse, error) {
	value, err := handler.service.Image(ctx, user.ID, *request)
	if err != nil {
		return nil, problem.From(err)
	}

	return imageResponse(value), nil
}

func imageResponse(data []byte) *models.ImageResponse {
	return &models.ImageResponse{CacheControl: "private, no-store", ContentType: "image/png", Body: data}
}

func (handler *Maps) Rebuild(ctx context.Context, user identity.Principal,
	_ *struct{},
) (*models.AcceptedResponse, error) {
	if err := handler.service.Rebuild(ctx, user.ID); err != nil {
		return nil, problem.From(err)
	}

	return accepted(), nil
}
