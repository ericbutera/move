package ingestion

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// PrepareMetadata fills a missing verified source relation through the existing replacement stages.
// Existing linked metadata, different originals and concurrent selections never get overwritten.
func (steps *Activities) PrepareMetadata(ctx context.Context, source activity.Import,
	expected activity.Reference,
) (activity.Replacement, error) {
	if source.Metadata == nil {
		return activity.Replacement{}, nil
	}

	current, err := steps.Replacements.ReplacementSource(ctx, source.UserID, source.ActivityID())
	if errors.Is(err, activity.ErrNotFound) {
		err = activity.ErrInvalidReference
	}

	if err != nil {
		return activity.Replacement{}, contentError(err)
	}

	if current.Expected != expected || !sameOriginal(current.Source, source) {
		return activity.Replacement{}, contentError(activity.ErrInvalidReference)
	}

	if current.Source.Metadata != nil {
		return activity.Replacement{}, nil
	}

	metadata, err := steps.Objects.ReadMetadata(ctx, source)
	if err != nil {
		return activity.Replacement{}, contentError(err)
	}

	if metadata.OriginalSHA256 != source.SHA256 || metadata.ActivityID == "" || !metadata.Provider.Valid() {
		return activity.Replacement{}, contentError(activity.ErrInvalidReference)
	}

	// Keep the first original descriptor; only add the newly verified metadata reference.
	current.Source.Metadata = source.Metadata
	current.RecordingID = uuid.NewSHA1(expected.RecordingID, []byte(source.Metadata.SHA256))

	return current, nil
}

func sameOriginal(first, second activity.Import) bool {
	return first.UserID == second.UserID && first.SHA256 == second.SHA256 &&
		first.RawActivity == second.RawActivity && first.SourceName() == second.SourceName() &&
		first.SourceID == second.SourceID
}
