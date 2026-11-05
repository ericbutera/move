package ingestion

import (
	"context"

	"github.com/ericbutera/move/internal/segment"
)

func (steps *Activities) SetSegmentProcessing(ctx context.Context,
	reference segment.Reference, status segment.ProcessingStatus,
) (bool, error) {
	return steps.Segments.SetProcessing(ctx, reference, status)
}
