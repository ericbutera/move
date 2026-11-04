package ingestion

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"go.temporal.io/sdk/temporal"
)

func (steps *Activities) ApplySegmentDeletion(ctx context.Context, reference segment.Reference) error {
	err := steps.Segments.Delete(ctx, reference)
	if errors.Is(err, segment.ErrNotFound) {
		return temporal.NewNonRetryableApplicationError(err.Error(), workflows.SegmentNotFoundError, nil)
	}

	if errors.Is(err, segment.ErrInvalidReference) {
		return temporal.NewNonRetryableApplicationError(err.Error(), "InvalidSegment", nil)
	}

	return err
}
