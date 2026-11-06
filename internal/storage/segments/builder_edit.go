package segments

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

func (repository *Repository) EditBuilder(_ context.Context, _ uuid.UUID, _ models.SegmentRequest) (models.SegmentBuilder, error) {
	return models.SegmentBuilder{}, segment.ErrImmutable
}
