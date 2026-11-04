//go:build integration

package activities_test

import (
	"io"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/bucket"
	"github.com/ericbutera/move/internal/testutil/fixtures"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func nativeRideSource(t *testing.T, objects *bucket.Bucket, owner uuid.UUID, filename string,
) (activity.Import, fixtures.Fixture) {
	t.Helper()
	sources := fixtures.Files(t, "rides")
	index := slices.IndexFunc(sources, func(source fixtures.Fixture) bool { return filepath.Base(source.File) == filename })
	require.NotEqual(t, -1, index, "ride fixture must exist: %s", filename)
	facts := sources[index]
	data := fixtures.Read(t, facts)
	original, err := objects.WriteArtifact(t.Context(), owner, filename, func(writer io.Writer) error {
		_, err := writer.Write(data)
		return err
	})
	require.NoError(t, err)
	require.Equal(t, facts.SHA256, original.SHA256)
	return activity.Import{
		UserID: owner, RawActivity: original.URI, SHA256: original.SHA256, OriginalFilename: filename,
	}, facts
}

func publishNativeRide(t *testing.T, steps *ingestion.Activities, source activity.Import) activity.Reference {
	t.Helper()
	id, err := steps.CreateActivitySamples(t.Context(), source)
	require.NoError(t, err)
	require.NoError(t, steps.CreateActivityDetail(t.Context(), source, id))
	require.NoError(t, steps.CreateActivitySummary(t.Context(), source, id))
	require.NoError(t, steps.CreateActivityRoute(t.Context(), source, id))
	reference, err := steps.SaveActivity(t.Context(), source, id)
	require.NoError(t, err)
	require.NoError(t, steps.CreateActivityViews(t.Context(), source, id))
	return reference
}
