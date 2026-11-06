package ingestion

import (
	"context"

	"github.com/ericbutera/move/internal/segment"
	"go.temporal.io/sdk/temporal"
)

func (steps *Activities) ApplySegmentReplacement(_ context.Context, _ segment.Reference) error {
	return temporal.NewNonRetryableApplicationError(segment.ErrImmutable.Error(), "ImmutableSegment", segment.ErrImmutable)
}
