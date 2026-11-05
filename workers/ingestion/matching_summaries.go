package ingestion

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
)

type MatchingSummaryOutputs interface {
	CreateMatchingSummaries(context.Context, []activity.Reference) error
}

func (steps *Activities) CreateMatchingSummaries(ctx context.Context, references []activity.Reference) error {
	return steps.Readiness.CreateMatchingSummaries(ctx, references)
}
