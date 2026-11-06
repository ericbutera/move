package ingestion

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

type AchievementOutputs interface {
	CreateAchievementSummaries(context.Context, []activity.Reference) error
	ClearAchievementSummaries(context.Context, uuid.UUID) error
}

func (steps *Activities) CreateActivityAchievements(ctx context.Context, references []activity.Reference) error {
	return steps.Achievements.CreateAchievementSummaries(ctx, references)
}

func (steps *Activities) ClearUserAchievementHighlights(ctx context.Context, owner uuid.UUID) error {
	return contentError(steps.Achievements.ClearAchievementSummaries(ctx, owner))
}
