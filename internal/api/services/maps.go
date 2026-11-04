package services

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

type HeatmapRepository interface {
	Metadata(context.Context, uuid.UUID, models.HeatmapRequest) (models.HeatmapMetadata, error)
	Tile(context.Context, uuid.UUID, models.HeatmapTileRequest) ([]byte, error)
}

type MapImageRepository interface {
	Image(context.Context, uuid.UUID, uuid.UUID, string) ([]byte, error)
}

type MapWorkflowStarter interface {
	RebuildMaps(context.Context, uuid.UUID) error
}
type Maps struct {
	heatmaps HeatmapRepository
	images   MapImageRepository
	starter  MapWorkflowStarter
}

func NewMaps(heatmaps HeatmapRepository, images MapImageRepository, starter MapWorkflowStarter) *Maps {
	return &Maps{heatmaps: heatmaps, images: images, starter: starter}
}

func (service *Maps) Metadata(ctx context.Context, owner uuid.UUID, request models.HeatmapRequest,
) (models.HeatmapMetadata, error) {
	if err := request.Validate(); err != nil {
		return models.HeatmapMetadata{}, err
	}

	return service.heatmaps.Metadata(ctx, owner, request)
}

func (service *Maps) Tile(ctx context.Context, owner uuid.UUID, request models.HeatmapTileRequest) ([]byte, error) {
	if err := request.Validate(); err != nil {
		return nil, err
	}

	return service.heatmaps.Tile(ctx, owner, request)
}

func (service *Maps) Image(ctx context.Context, owner uuid.UUID, request models.ActivityImageRequest) ([]byte, error) {
	if request.Theme != "light" && request.Theme != "dark" {
		return nil, segment.ErrInvalid
	}

	return service.images.Image(ctx, owner, request.ID, request.Theme)
}

func (service *Maps) Rebuild(ctx context.Context, owner uuid.UUID) error {
	return service.starter.RebuildMaps(ctx, owner)
}
