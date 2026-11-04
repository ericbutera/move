package ingestion

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
)

type AchievementOutputs interface {
	CreateAchievementSummaries(context.Context, []activity.Reference) error
}

func (steps *Activities) CreateActivityAchievements(ctx context.Context, references []activity.Reference) error {
	return steps.Achievements.CreateAchievementSummaries(ctx, references)
}
