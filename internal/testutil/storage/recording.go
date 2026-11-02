package storage

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/recordings"
)

// PublishRecording completes a repository fixture through the real output stages.
func PublishRecording(ctx context.Context, repository *recordings.Repository, value activity.Recording,
) (string, error) {
	id, err := repository.CreateSamples(ctx, value)
	if err != nil {
		return "", err
	}

	source := activity.Import(value.Source)
	if err := repository.SaveDetail(ctx, source, id, activity.SourceMetadata{}); err != nil {
		return "", err
	}

	if err := repository.SaveSummary(ctx, source, id); err != nil {
		return "", err
	}

	if err := repository.SaveRoute(ctx, source, id); err != nil {
		return "", err
	}

	return id, nil
}
