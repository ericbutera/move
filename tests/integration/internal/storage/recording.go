//go:build integration

package storage

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/stretchr/testify/require"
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

// CompleteRecording publishes and reads back a complete fixture with its verified reference.
func CompleteRecording(t *testing.T, repository *recordings.Repository, value activity.Recording,
) (activity.Recording, activity.Reference) {
	t.Helper()

	id, err := PublishRecording(t.Context(), repository, value)
	require.NoError(t, err)

	saved, reference, err := repository.Read(t.Context(), activity.Import(value.Source), id)
	require.NoError(t, err)

	return saved, reference
}

// RequireRetainedRecording verifies that a mutation preserved the source, observations and checksum.
func RequireRetainedRecording(t *testing.T, repository *recordings.Repository,
	original activity.Recording, reference activity.Reference,
) {
	t.Helper()

	retained, verified, err := repository.Read(t.Context(),
		activity.Import(original.Source), reference.RecordingID.String())
	require.NoError(t, err)
	require.Equal(t, reference, verified)
	require.Equal(t, original, retained)
}
