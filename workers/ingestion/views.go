package ingestion

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// SegmentOutputs persists matching and pages the selected history for new definitions.
type SegmentOutputs interface {
	MatchActivity(context.Context, activity.Reference) error
	ActivityPage(context.Context, uuid.UUID, uuid.UUID) ([]activity.Reference, error)
}

func (steps *Activities) CreateActivityViews(ctx context.Context, source activity.Import, id string) error {
	return contentError(steps.Recordings.SaveViews(ctx, source, id))
}

func (steps *Activities) MatchActivitySegments(ctx context.Context, reference activity.Reference) error {
	return contentError(steps.Segments.MatchActivity(ctx, reference))
}

func (steps *Activities) ListSegmentActivities(ctx context.Context, owner, after uuid.UUID,
) ([]activity.Reference, error) {
	return steps.Segments.ActivityPage(ctx, owner, after)
}
