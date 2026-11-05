//go:build integration

package activities_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func publishPresentation(t *testing.T, client *ent.Client, owner uuid.UUID, sport activity.Sport, hash string,
) uuid.UUID {
	t.Helper()

	value := recording.New(activity.Import{
		UserID: owner, SHA256: strings.Repeat(hash, 64), RawActivity: "file:///" + hash,
	})
	value.Summary = activity.Summary{
		Title: "Recorded ride", Sport: sport, StartedAt: new(time.Date(2026, 11, 2, 12, 0, 0, 0, time.UTC)),
		Metrics: activity.Metrics{Distance: new(600.0), Elapsed: new(60.0)},
	}
	latitude := 35.0 + float64(hash[0]-'a')/100
	value.Samples = []activity.Sample{
		{Latitude: new(latitude), Longitude: new(-82.0), HeartRate: new(100.0), Power: new(0.0)},
		{Latitude: new(latitude + 0.01), Longitude: new(-82.01), HeartRate: new(140.0), Power: new(200.0)},
		{Latitude: new(latitude + 0.02), Longitude: new(-82.02), Break: true},
		{Latitude: new(latitude + 0.03), Longitude: new(-82.03)},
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
	require.Equal(t, "sample-mean", saved.Metrics.Provenance["average_heart_rate"])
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
	publishPresentation(t, client, owner, activity.SportRoadRide, "b")
	publishPresentation(t, client, other, activity.SportMountainBike, "c")
	route, err := services.NewActivities(repository).Route(t.Context(), owner, id)
	require.NoError(t, err)
	require.Equal(t, "ready", route.Status)
	require.False(t, route.Simplified)
	require.Len(t, route.Parts, 2)
	require.Len(t, route.Parts[0].Points, 2)
	require.InDelta(t, 35.0, route.Parts[0].Points[0].Latitude, 1e-9)
	_, err = services.NewActivities(repository).Route(t.Context(), other, id)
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
	query := models.ListRequest{Limit: 1, Sport: models.SportFilter(activity.SportMountainBike)}
	first, err := repository.FindPage(t.Context(), owner, query)
	require.NoError(t, err)
	require.Len(t, first, 2)
	require.Equal(t, activity.SportMountainBike, first[0].Sport)
	query = nextListRequest(t, query, first)
	second, err := repository.FindPage(t.Context(), owner, query)
	require.NoError(t, err)
	require.Len(t, second, 1)
	require.NotEqual(t, first[0].ID, second[0].ID)
	require.Equal(t, activity.SportMountainBike, second[0].Sport)
}

func TestRouteReadRetainsPointBudget(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	id := publishPresentation(t, client, owner, activity.SportMountainBike, "a")
	repository := activities.NewRepository(client)
	recordingID, err := repository.SelectedRecording(t.Context(), owner, id)
	require.NoError(t, err)
	_, err = client.ExecContext(t.Context(), `UPDATE recording_route_displays SET route=(
 SELECT ST_Multi(ST_SetSRID(ST_MakeLine(ST_MakePoint(-82+point/1000000.0,35) ORDER BY point),4326))
 FROM generate_series(1,100001) point)
 WHERE recording_id=$1`, recordingID)
	require.NoError(t, err)
	route, err := services.NewActivities(repository).Route(t.Context(), owner, id)
	require.NoError(t, err)
	require.Empty(t, route.Parts)
	require.Equal(t, "unavailable", route.Status)
	require.Equal(t, "point_limit", route.UnavailableReason)
}

func nextListRequest(t *testing.T, request models.ListRequest, rows []activity.Saved) models.ListRequest {
	t.Helper()

	page, err := models.NewActivityPage(request, rows)
	require.NoError(t, err)
	require.NotNil(t, page.NextCursor)

	request.Cursor = *page.NextCursor

	prepared, err := request.Prepare()
	require.NoError(t, err)

	return prepared
}
