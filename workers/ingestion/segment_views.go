package ingestion

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// SegmentViews keeps comparison, standings and historical awards independently retryable.
type SegmentViews interface {
	CreateActivityEffortViews(context.Context, activity.Reference) error
	CreateEffortViews(context.Context, activity.Reference, uuid.UUID) error
	CreateSplitBests(context.Context, uuid.UUID, uuid.UUID) error
	CreateStandings(context.Context, uuid.UUID, uuid.UUID) error
	CreateOverallStandings(context.Context, uuid.UUID) error
	CreateAchievements(context.Context, uuid.UUID, uuid.UUID) error
	RebuildEarnedAwards(context.Context, uuid.UUID, uuid.UUID) error
}

func (steps *Activities) CreateActivityEffortViews(ctx context.Context, reference activity.Reference) error {
	return steps.SegmentViews.CreateActivityEffortViews(ctx, reference)
}

func (steps *Activities) CreateEffortViews(ctx context.Context, reference activity.Reference, id uuid.UUID) error {
	return steps.SegmentViews.CreateEffortViews(ctx, reference, id)
}

func (steps *Activities) CreateStandings(ctx context.Context, owner, id uuid.UUID) error {
	return steps.SegmentViews.CreateStandings(ctx, owner, id)
}

func (steps *Activities) CreateAchievements(ctx context.Context, owner, id uuid.UUID) error {
	return steps.SegmentViews.CreateAchievements(ctx, owner, id)
}

func (steps *Activities) CreateSplitBests(ctx context.Context, owner, id uuid.UUID) error {
	return steps.SegmentViews.CreateSplitBests(ctx, owner, id)
}

func (steps *Activities) RebuildEarnedAchievements(ctx context.Context, owner, id uuid.UUID) error {
	return steps.SegmentViews.RebuildEarnedAwards(ctx, owner, id)
}

func (steps *Activities) CreateOverallStandings(ctx context.Context, id uuid.UUID) error {
	return steps.SegmentViews.CreateOverallStandings(ctx, id)
}
