//go:build integration

package activities_test

import (
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/ericbutera/move/internal/testutil/fixtures"
	objectstorage "github.com/ericbutera/move/internal/testutil/storage"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/stretchr/testify/require"
)

func TestLumberjackRidePreservesNativeRecordingAndFullRoute(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	objects := objectstorage.Objects(t)
	source, facts := nativeRideSource(t, objects, teststorage.User(t, client), "Lumberjack_100.fit")
	recorded, summaries := recordings.New(client), activities.NewRepository(client)
	steps := &ingestion.Activities{Objects: objects, Recordings: recorded, Summaries: summaries, Climbs: summaries}
	reference := publishNativeRide(t, steps, source)
	requireNativeClimbs(t, summaries, reference)
	requireNativeZones(t, client, reference)
	saved, verified, err := recorded.Read(t.Context(), source, reference.RecordingID.String())
	require.NoError(t, err)
	require.Equal(t, reference, verified)
	fixtures.AssertRecording(t, facts, saved)
	detail, err := summaries.Get(t.Context(), reference.UserID, reference.ID)
	require.NoError(t, err)
	fixtures.AssertSummary(t, facts, detail.Summary)
	fixture := routeDisplayFixture{client: client, reference: reference, saved: saved}
	route := fixture.read(t)
	require.Equal(t, "ready", route.Status)
	require.False(t, route.Simplified)
	// Three timer-boundary singleton samples remain stored but cannot form route lines.
	requireRouteSamples(t, route.Parts, saved.Samples[:97], saved.Samples[98:12356], saved.Samples[12357:35796])
	for _, index := range []int{97, 12356, 35796} {
		require.True(t, saved.Samples[index].Break, "singleton sample %d is a timer boundary", index)
	}
	fixture.requireGeometryCounts(t, 35794, 0)
	require.Equal(t, reference, publishNativeRide(t, steps, source), "same retained source reuses the completed recording")
	require.Equal(t, route, fixture.read(t))
}

func TestSavedRoutePartsReadInPartOrder(t *testing.T) {
	t.Parallel()
	fixture := publishRouteDisplay(t, []int{2, 2})
	original := fixture.read(t)
	// Reverse logical part order without depending on physical row or index order.
	_, err := fixture.client.ExecContext(t.Context(),
		"UPDATE route_parts SET part_no=100-part_no WHERE recording_id=$1", fixture.reference.RecordingID)
	require.NoError(t, err)
	require.Equal(t, []activity.RoutePart{original.Parts[1], original.Parts[0]}, fixture.read(t).Parts)
}

func requireRouteSamples(t *testing.T, parts []activity.RoutePart, samples ...[]activity.Sample) {
	t.Helper()
	require.Equal(t, len(samples), len(parts), "route parts must preserve the native timer boundaries")
	for part, points := range samples {
		require.Equal(t, len(points), len(parts[part].Points), "point count in part %d", part)
		for index, sample := range points {
			point := parts[part].Points[index]
			require.InDelta(t, *sample.Latitude, point.Latitude, 1e-9, "latitude in part %d at point %d", part, index)
			require.InDelta(t, *sample.Longitude, point.Longitude, 1e-9, "longitude in part %d at point %d", part, index)
		}
	}
}

func TestLargeRouteSavesBoundedDisplayWithoutChangingSourceOrParts(t *testing.T) {
	t.Parallel()
	fixture := publishRouteDisplay(t, []int{activity.MaxRouteDisplayPoints, 2})
	route := fixture.read(t)
	require.Equal(t, "ready", route.Status)
	require.True(t, route.Simplified)
	require.Equal(t, []activity.RoutePart{
		{Points: []activity.Coordinate{{Latitude: 35, Longitude: -82}, {Latitude: 35, Longitude: -81.900001}}},
		{Points: []activity.Coordinate{{Latitude: 35.001, Longitude: -82}, {Latitude: 35.001, Longitude: -81.999999}}},
	}, route.Parts)
	require.Len(t, fixture.saved.Samples, activity.MaxRouteDisplayPoints+2)
	require.Equal(t, new(12345.0), fixture.saved.Summary.Metrics.Distance)
	fixture.requireGeometryCounts(t, activity.MaxRouteDisplayPoints+2, 4)
	require.NoError(t, recordings.New(fixture.client).SaveRoute(t.Context(), activity.Import(fixture.saved.Source),
		fixture.reference.RecordingID.String()))
	require.Equal(t, route, fixture.read(t), "completed route retry preserves the projection")
}

func TestFragmentedRouteReportsUnavailableWithoutJoiningParts(t *testing.T) {
	t.Parallel()
	counts := make([]int, activity.MaxRouteDisplayParts+1)
	for index := range counts {
		counts[index] = 2
	}
	fixture := publishRouteDisplay(t, counts)
	route := fixture.read(t)
	require.Equal(t, "unavailable", route.Status)
	require.Equal(t, "part_limit", route.UnavailableReason)
	require.Empty(t, route.Parts)
	fixture.requireGeometryCounts(t, 2*(activity.MaxRouteDisplayParts+1), 0)
}

func TestRouteWithoutGPSReportsEmpty(t *testing.T) {
	t.Parallel()
	fixture := publishRouteDisplay(t, nil)
	route := fixture.read(t)
	require.Equal(t, "empty", route.Status)
	require.Empty(t, route.Parts)
	require.Empty(t, route.UnavailableReason)
}

func TestOversizedSavedDisplayIsNotSerializedAsReady(t *testing.T) {
	t.Parallel()
	fixture := publishRouteDisplay(t, []int{2})
	_, err := fixture.client.ExecContext(t.Context(), `UPDATE route_parts SET display_route=(
 SELECT ST_SetSRID(ST_MakeLine(ST_MakePoint(-82+point/1000000.0,35) ORDER BY point),4326)
 FROM generate_series(1,100001) point) WHERE recording_id=$1`, fixture.reference.RecordingID)
	require.NoError(t, err)
	route := fixture.read(t)
	require.Equal(t, "unavailable", route.Status)
	require.Equal(t, "point_limit", route.UnavailableReason)
	require.Empty(t, route.Parts)
}

type routeDisplayFixture struct {
	client    *ent.Client
	reference activity.Reference
	saved     activity.Recording
}

func publishRouteDisplay(t *testing.T, counts []int) routeDisplayFixture {
	t.Helper()
	client := teststorage.Client(t)
	value := recording.New(activity.Import{
		UserID: teststorage.User(t, client),
		SHA256: strings.Repeat("a", 64), RawActivity: "file:///route-display.gpx",
	})
	value.Summary = activity.Summary{
		Title: "Route display fixture", Sport: activity.SportMountainBike,
		Metrics: activity.Metrics{Distance: new(12345.0), Provenance: map[string]string{"distance": "recorded-session"}},
	}
	value.Samples = routeDisplaySamples(counts)
	saved, reference := teststorage.CompleteRecording(t, recordings.New(client), value)
	require.NoError(t, activities.NewRepository(client).Save(t.Context(), saved, reference))
	return routeDisplayFixture{client: client, reference: reference, saved: saved}
}

func routeDisplaySamples(counts []int) []activity.Sample {
	count := 0
	for _, length := range counts {
		count += length
	}
	result := make([]activity.Sample, 0, count)
	for part, length := range counts {
		for index := range length {
			result = append(result, activity.Sample{
				Latitude:  new(35 + float64(part)*0.001),
				Longitude: new(-82 + float64(index)*0.000001), Break: index == 0,
			})
		}
	}
	return result
}

func (fixture routeDisplayFixture) read(t *testing.T) activity.Route {
	t.Helper()
	repository := activities.NewRepository(fixture.client)
	saved, err := repository.Get(t.Context(), fixture.reference.UserID, fixture.reference.ID)
	require.NoError(t, err)
	require.Equal(t, len(fixture.saved.Samples) > 0, saved.HasRoute, "availability describes retained source geometry")
	route, err := services.NewActivities(repository).Route(t.Context(), fixture.reference.UserID, fixture.reference.ID)
	require.NoError(t, err)
	return route
}

func (fixture routeDisplayFixture) requireGeometryCounts(t *testing.T, source, display int) {
	t.Helper()
	rows, err := fixture.client.QueryContext(t.Context(), `SELECT COALESCE(sum(ST_NPoints(route)),0),
 COALESCE(sum(ST_NPoints(display_route)),0) FROM route_parts WHERE recording_id=$1`, fixture.reference.RecordingID)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	require.True(t, rows.Next())
	var sourceCount, displayCount int
	require.NoError(t, rows.Scan(&sourceCount, &displayCount))
	require.Equal(t, []int{source, display}, []int{sourceCount, displayCount})
	require.NoError(t, rows.Err())
}
