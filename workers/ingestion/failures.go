package ingestion

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
)

type AnalysisFailures interface {
	RecordViewFailure(context.Context, activity.Reference, string) error
	RecordMatchingFailure(context.Context, activity.Reference, string) error
	RecordFitnessFailure(context.Context, activity.Reference, string) error
}

func (steps *Activities) RecordViewFailure(ctx context.Context, reference activity.Reference, message string) error {
	return steps.Failures.RecordViewFailure(ctx, reference, message)
}

func (steps *Activities) RecordMatchingFailure(ctx context.Context,
	reference activity.Reference, message string,
) error {
	return steps.Failures.RecordMatchingFailure(ctx, reference, message)
}

func (steps *Activities) RecordFitnessFailure(ctx context.Context,
	reference activity.Reference, message string,
) error {
	return steps.Failures.RecordFitnessFailure(ctx, reference, message)
}
