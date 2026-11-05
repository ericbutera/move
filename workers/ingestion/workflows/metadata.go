package workflows

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"go.temporal.io/sdk/workflow"
)

const PrepareMetadata = "activity.prepare-metadata"

// applyMetadata handles a later archive relation without adding a child finalizer.
func applyMetadata(ctx workflow.Context, source activity.Import, reference activity.Reference,
) (activity.Reference, error) {
	if source.Metadata == nil {
		return reference, nil
	}

	var replacement activity.Replacement
	if err := workflow.ExecuteActivity(ctx, PrepareMetadata, source, reference).Get(ctx, &replacement); err != nil {
		return activity.Reference{}, err
	}

	if replacement.RecordingID == uuid.Nil {
		return reference, nil
	}

	return replacementOutputs(ctx, replacement)
}
