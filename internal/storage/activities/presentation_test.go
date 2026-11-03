//go:build integration

package activities_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
	teststorage "github.com/ericbutera/move/internal/testutil/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func publishPresentation(t *testing.T, client *ent.Client, owner uuid.UUID, sport activity.Sport, hash string) uuid.UUID {
	t.Helper()
	value := recording.New(activity.Import{UserID: owner, SHA256: strings.Repeat(hash, 64), RawActivity: "file:///" + hash})
	value.Summary = activity.Summary{
		Title: "Recorded ride", Sport: sport, StartedAt: new(time.Date(2026, 11, 2, 12, 0, 0, 0, time.UTC)),
		Metrics: activity.Metrics{Distance: new(600.0), Elapsed: new(60.0)},
	}
	value.Samples = []activity.Sample{
		{Latitude: new(35.0), Longitude: new(-82.0), HeartRate: new(100.0), Power: new(0.0)},
		{Latitude: new(35.01), Longitude: new(-82.01), HeartRate: new(140.0), Power: new(200.0)},
		{Latitude: new(35.02), Longitude: new(-82.02), Break: true},
		{Latitude: new(35.03), Longitude: new(-82.03)},
	}
	repository := recordings.New(client)
	id, err := teststorage.PublishRecording(t.Context(), repository, value)
	require.NoError(t, err)
	saved, reference, err := repository.Summary(t.Context(), activity.Import(value.Source), id)
	require.NoError(t, err)
	require.NoError(t, activities.NewRepository(client).Save(t.Context(), saved, reference))
	return reference.ID
}

func TestSavedSignalSummaries(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner, other := teststorage.User(t, client), teststorage.User(t, client)
	id := publishPresentation(t, client, owner, activity.SportMountainBike, "a")
	repository := activities.NewRepository(client)
	saved, err := repository.Get(t.Context(), owner, id)
	require.NoError(t, err)
	require.InDelta(t, 120.0, *saved.Metrics.AverageHeartRate, 1e-9)
	require.InDelta(t, 10.0, *saved.Metrics.AverageSpeed, 1e-9)
	require.InDelta(t, 100.0, *saved.Metrics.AveragePower, 1e-9)
	require.Equal(t, "sample-mean-v1", saved.Metrics.Provenance["average_heart_rate"])
	_, err = repository.Get(t.Context(), other, id)
	require.ErrorIs(t, err, activity.ErrNotFound)
}

func TestSavedRoutesPreserveBreaksAndOwnership(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner, other := teststorage.User(t, client), teststorage.User(t, client)
	id := publishPresentation(t, client, owner, activity.SportMountainBike, "a")
	repository := activities.NewRepository(client)
	saved, err := repository.Get(t.Context(), owner, id)
	require.NoError(t, err)
	require.True(t, saved.HasRoute)
	route, err := repository.Route(t.Context(), owner, id)
	require.NoError(t, err)
	require.Len(t, route.Parts, 2)
	require.Len(t, route.Parts[0].Points, 2)
	_, err = repository.Route(t.Context(), other, id)
	require.ErrorIs(t, err, activity.ErrNotFound)
}

func TestSportFilteringPrecedesCursorPagination(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	publishPresentation(t, client, owner, activity.SportMountainBike, "a")
	publishPresentation(t, client, owner, activity.SportRoadRide, "b")
	publishPresentation(t, client, owner, activity.SportMountainBike, "c")
	repository := activities.NewRepository(client)
	first, err := repository.List(t.Context(), owner, activity.PageRequest{Limit: 1, Sport: activity.SportMountainBike})
	require.NoError(t, err)
	require.Len(t, first.Activities, 1)
	require.NotNil(t, first.NextCursor)
	second, err := repository.List(t.Context(), owner, activity.PageRequest{Limit: 1, Sport: activity.SportMountainBike, Cursor: *first.NextCursor})
	require.NoError(t, err)
	require.Len(t, second.Activities, 1)
	require.Nil(t, second.NextCursor)
	require.NotEqual(t, first.Activities[0].ID, second.Activities[0].ID)
	require.Equal(t, activity.SportMountainBike, second.Activities[0].Sport)
	_, err = repository.List(t.Context(), owner, activity.PageRequest{Limit: 1, Sport: activity.SportRoadRide, Cursor: *first.NextCursor})
	require.ErrorIs(t, err, activity.ErrInvalidCursor)
}
