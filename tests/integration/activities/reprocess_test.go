//go:build integration

package activities_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/recordings"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestReplacementPreservesEditsIsRetryableAndCannotOverwriteNewerSelectionsOrDeletion(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	start := time.Date(2026, time.November, 1, 12, 0, 0, 0, time.UTC)
	value := activity.Recording{
		Kind: activity.KindActivity, Source: activity.Source{
			UserID: owner, SHA256: strings.Repeat("a", 64), RawActivity: "file:///ride.fit", OriginalFilename: "ride.fit",
		},
		Summary: activity.Summary{
			Title: "Native summary", Sport: activity.SportRide, StartedAt: &start,
			Metrics: activity.Metrics{Moving: new(3600.0)},
		},
	}
	recorded, summaries := recordings.New(client), activities.NewRepository(client)
	originalID, err := teststorage.PublishRecording(t.Context(), recorded, value)
	require.NoError(t, err)
	original, reference, err := recorded.Summary(t.Context(), activity.Import(value.Source), originalID)
	require.NoError(t, err)
	require.NoError(t, summaries.Save(t.Context(), original, reference))
	_, err = summaries.Update(t.Context(), owner, models.UpdateActivityRequest{
		ID:   reference.ID,
		Body: models.ActivityPatch{Title: new("My title")},
	})
	require.NoError(t, err)
	value.SnapshotID = uuid.New()
	value.Summary.Metrics.Moving = new(7200.0)
	id, err := teststorage.PublishRecording(t.Context(), recorded, value)
	require.NoError(t, err)
	before, err := summaries.Detail(t.Context(), owner, reference.ID)
	require.NoError(t, err)
	require.Equal(t, 3600.0, *before.Metrics.Moving)
	replacement, current, err := recorded.Summary(t.Context(), activity.Import(value.Source), id)
	require.NoError(t, err)
	require.NoError(t, summaries.Replace(t.Context(), replacement, current, reference))
	require.NoError(t, summaries.Replace(t.Context(), replacement, current, reference), "lost completion retries reuse publication")
	after, err := summaries.Detail(t.Context(), owner, reference.ID)
	require.NoError(t, err)
	require.Equal(t, "My title", after.Title)
	require.Equal(t, 7200.0, *after.Metrics.Moving)
	require.ErrorIs(t, summaries.Replace(t.Context(), original, reference, reference), activity.ErrInvalidReference)
	_, err = summaries.ReplacementSource(t.Context(), teststorage.User(t, client), reference.ID)
	require.ErrorIs(t, err, activity.ErrNotFound)
	require.NoError(t, summaries.Delete(t.Context(), owner, reference.ID))
	require.ErrorIs(t, summaries.Replace(t.Context(), replacement, current, reference), activity.ErrInvalidReference)
}
