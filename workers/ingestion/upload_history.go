package ingestion

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
)

type UploadHistory interface {
	Update(context.Context, activity.UploadOutcome) error
}

func (steps *Activities) RecordUploadOutcome(ctx context.Context, outcome activity.UploadOutcome) error {
	return steps.Uploads.Update(ctx, outcome)
}
