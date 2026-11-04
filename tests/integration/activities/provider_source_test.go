//go:build integration

package activities_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/recordings"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestDuplicateProviderSourceDoesNotUndoExplicitReprocessing(t *testing.T) {
	t.Parallel()
	fixture := newProviderActivity(t)
	reprocessed := fixture.reprocess(t, 7200)

	require.NoError(t, fixture.repository.Save(t.Context(), fixture.original, fixture.first))

	fixture.requireSelection(t, reprocessed)
	require.Equal(t, new(7200.0), fixture.details(t).Metrics.Moving)
	teststorage.RequireRetainedRecording(t, recordings.New(fixture.client), fixture.original, fixture.first)
}

func TestChangedProviderSourcePreservesEditsAndOriginal(t *testing.T) {
	t.Parallel()
	fixture := newProviderActivity(t)
	_, err := fixture.repository.Update(t.Context(), fixture.first.UserID, models.UpdateActivityRequest{
		ID: fixture.first.ID, Body: models.ActivityPatch{Title: new("My title"), Sport: new(models.SportFilter(activity.SportWalk))},
	})
	require.NoError(t, err)
	updated, next := fixture.capture(t, "b")

	require.NoError(t, fixture.repository.Save(t.Context(), updated, next))

	selected := fixture.requireSelection(t, next)
	require.Equal(t, updated.Source.SHA256, selected.Sha256)
	details := fixture.details(t)
	require.Equal(t, "My title", details.Title)
	require.Equal(t, activity.SportWalk, details.Sport)
	teststorage.RequireRetainedRecording(t, recordings.New(fixture.client), fixture.original, fixture.first)
}

func TestDuplicateProviderPublicationPreservesDiagnostics(t *testing.T) {
	t.Parallel()
	fixture := newProviderActivity(t)
	updated, next := fixture.capture(t, "b")
	require.NoError(t, fixture.repository.Save(t.Context(), updated, next))
	require.NoError(t, fixture.client.Activity.UpdateOneID(next.ID).SetMatchingError("retained diagnostic").Exec(t.Context()))

	require.NoError(t, fixture.repository.Save(t.Context(), updated, next))

	selected := fixture.requireSelection(t, next)
	require.Equal(t, new("retained diagnostic"), selected.MatchingError)
}

func TestProviderSourceChangeCannotReviveATombstone(t *testing.T) {
	t.Parallel()
	fixture := newProviderActivity(t)
	require.NoError(t, fixture.repository.Delete(t.Context(), fixture.first.UserID, fixture.first.ID))
	updated, next := fixture.capture(t, "b")

	require.NoError(t, fixture.repository.Save(t.Context(), updated, next))

	require.NotNil(t, fixture.requireSelection(t, fixture.first).DeletedAt)
}

// A content hash does not order two distinct captures. The delivery contract supplies order.
func TestDistinctProviderCapturesFollowDeliveryOrder(t *testing.T) {
	t.Parallel()

	fixture := newProviderActivity(t)
	updated, next := fixture.capture(t, "b")
	require.NoError(t, fixture.repository.Save(t.Context(), updated, next))
	fixture.requireSelection(t, next)

	require.NoError(t, fixture.repository.Save(t.Context(), fixture.original, fixture.first))
	fixture.requireSelection(t, fixture.first)
	teststorage.RequireRetainedRecording(t, recordings.New(fixture.client), updated, next)
}
