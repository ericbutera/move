package ingestion

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"go.temporal.io/sdk/temporal"
)

func (steps *Activities) ApplySegmentReplacement(ctx context.Context, reference segment.Reference) error {
	replacement := reference.Replacement
	if replacement == nil {
		return segment.ErrInvalidReference
	}

	source := activity.Import{UserID: reference.UserID, RawActivity: replacement.Original.URI, SHA256: replacement.Original.SHA256, OriginalFilename: "activity-segment.gpx"}

	data, err := steps.Objects.ReadRawActivity(ctx, source)
	if err != nil {
		return contentError(err)
	}

	value, err := segment.Decode(ctx, source.OriginalFilename, data)
	if err != nil {
		return temporal.NewNonRetryableApplicationError(err.Error(), "InvalidSegment", nil)
	}

	value.SourceURI, value.SHA256 = source.RawActivity, source.SHA256
	value.Builder = &replacement.Source

	err = steps.Segments.Replace(ctx, reference, value)
	if errors.Is(err, segment.ErrBuilderChanged) || errors.Is(err, segment.ErrNotFound) || errors.Is(err, segment.ErrInvalidEdit) || errors.Is(err, segment.ErrInvalidReference) {
		return temporal.NewNonRetryableApplicationError(err.Error(), "InvalidSegment", nil)
	}

	return err
}
