//go:build integration

package fitness_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	fitnessmodel "github.com/ericbutera/move/internal/fitness"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/fitness"
	"github.com/ericbutera/move/internal/storage/recordings"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestSavedFitnessRebuildsAfterSportChangesAndDeletionWithoutCrossingOwners(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner, other := teststorage.User(t, client), teststorage.User(t, client)
	start := time.Date(2026, time.November, 1, 12, 0, 0, 0, time.UTC)
	reference := saveRide(t, client, owner, start)
	summaries := activities.NewRepository(client)

	repository := fitness.New(client)
	pending, err := repository.PendingPage(t.Context(), owner, uuid.Nil)
	require.NoError(t, err)
	require.Equal(t, []activity.Reference{reference}, pending)
	require.NoError(t, repository.SaveLoad(t.Context(), reference))
	require.NoError(t, repository.Publish(t.Context(), owner, start.AddDate(0, 0, 2)))
	request := models.FitnessRequest{StartDate: "2026-11-01", EndDate: "2026-11-03"}
	history, err := repository.History(t.Context(), owner, request, start.AddDate(0, 0, 2))
	require.NoError(t, err)
	require.Len(t, history.Points, 3)
	require.False(t, history.Pending)
	require.NoError(t, repository.SaveLoad(t.Context(), reference), "late analysis must be idempotent")
	history, err = repository.History(t.Context(), owner, request, start.AddDate(0, 0, 2))
	require.NoError(t, err)
	require.False(t, history.Pending, "repeated load creation must not dirty a published history")
	pending, err = repository.PendingPage(t.Context(), owner, uuid.Nil)
	require.NoError(t, err)
	require.Empty(t, pending)
	owners, err := repository.OwnerPage(t.Context(), uuid.Nil)
	require.NoError(t, err)
	require.Contains(t, owners, owner)
	require.NotContains(t, owners, other)
	require.InDelta(t, 56.25, history.Points[0].TrainingLoad, 1e-8)
	hidden, err := repository.History(t.Context(), other, request, start.AddDate(0, 0, 2))
	require.NoError(t, err)
	require.Empty(t, hidden.Points)
	_, err = summaries.Update(t.Context(), owner, models.UpdateActivityRequest{
		ID:   reference.ID,
		Body: models.ActivityPatch{Sport: new(models.SportFilter(activity.SportRun))},
	})
	require.NoError(t, err)
	require.NoError(t, repository.SaveLoad(t.Context(), reference))
	require.NoError(t, repository.Publish(t.Context(), owner, start.AddDate(0, 0, 2)))
	history, err = repository.History(t.Context(), owner, request, start.AddDate(0, 0, 2))
	require.NoError(t, err)
	require.Zero(t, history.Points[0].TrainingLoad)
	require.Zero(t, history.Points[2].Fitness)
	require.NoError(t, summaries.Delete(t.Context(), owner, reference.ID))
	require.NoError(t, repository.SaveLoad(t.Context(), reference), "a late load cannot revive a deleted activity")
	require.NoError(t, repository.Publish(t.Context(), owner, start.AddDate(0, 0, 2)))
}

func saveRide(t *testing.T, client *ent.Client, owner uuid.UUID, start time.Time) activity.Reference {
	t.Helper()

	value := activity.Recording{
		Kind: activity.KindActivity, Source: activity.Source{
			UserID: owner, SHA256: strings.Repeat("a", 64), RawActivity: "file:///ride.fit", OriginalFilename: "ride.fit",
		},
		Summary: activity.Summary{
			Title: "Native summary", Sport: activity.SportRide, StartedAt: &start,
			Metrics: activity.Metrics{Moving: new(3600.0), AverageHeartRate: new(150.0), MaxHeartRate: new(200.0)},
		},
	}
	recordingRepository := recordings.New(client)
	id, err := teststorage.PublishRecording(t.Context(), recordingRepository, value)
	require.NoError(t, err)
	saved, reference, err := recordingRepository.Summary(t.Context(), activity.Import(value.Source), id)
	require.NoError(t, err)
	require.NoError(t, activities.NewRepository(client).Save(t.Context(), saved, reference))

	return reference
}

func TestPublicationWritesMoreThanOneBatchAndRetainsTheDirtyBoundary(t *testing.T) {
	t.Parallel()

	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	start := time.Date(2024, time.January, 1, 12, 0, 0, 0, time.UTC)
	reference := saveRide(t, client, owner, start)
	repository := fitness.New(client)
	require.NoError(t, repository.SaveLoad(t.Context(), reference))
	end := start.AddDate(0, 0, 600)
	require.NoError(t, repository.Publish(t.Context(), owner, end))
	request := models.FitnessRequest{StartDate: start.Format(time.DateOnly), EndDate: end.Format(time.DateOnly)}
	history, err := repository.History(t.Context(), owner, request, end)
	require.NoError(t, err)
	require.Len(t, history.Points, 601)
	require.False(t, history.Pending)
	expected := fitnessmodel.Advance(start, end, map[string]fitnessmodel.Day{
		start.Format(time.DateOnly): {TrainingLoad: 56.25, ActivityCount: 1},
	}, fitnessmodel.Day{})
	require.Equal(t, expected, history.Points)
	// A later explicit invalidation must not lose an earlier deleted contribution.
	require.NoError(t, activities.NewRepository(client).Delete(t.Context(), owner, reference.ID))
	require.NoError(t, repository.InvalidateOwner(t.Context(), owner))
	require.NoError(t, repository.Publish(t.Context(), owner, end))
	history, err = repository.History(t.Context(), owner, request, end)
	require.NoError(t, err)
	require.Len(t, history.Points, 601)
	require.Zero(t, history.Points[0].TrainingLoad)
	require.Zero(t, history.Points[600].Fitness)
	require.False(t, history.Pending)
}
