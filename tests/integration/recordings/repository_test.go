//go:build integration

package recordings_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording/gpx"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
	objectstorage "github.com/ericbutera/move/internal/testutil/storage"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func setup(t *testing.T) (*ent.Client, *recordings.Repository, activity.Import, activity.Recording) {
	t.Helper()

	client := teststorage.Client(t)
	objects := objectstorage.Objects(t)
	data := `<gpx xmlns="http://www.topografix.com/GPX/1/1" version="1.1"><trk><type>road_cycling</type>
 <trkseg><trkpt lat="35" lon="-82"><time>2026-11-01T08:00:00.123456789Z</time></trkpt>
 <trkpt lat="35.001" lon="-82.001"><time>2026-11-01T08:00:10.123456789Z</time></trkpt>
 <trkpt><time>2026-11-01T08:00:20.123456789Z</time></trkpt>
 <trkpt lat="35.002" lon="-82.002"><time>2026-11-01T08:00:30.123456789Z</time></trkpt></trkseg>
 <trkseg><trkpt lat="35.003" lon="-82.003"><time>2026-11-01T08:00:40.123456789Z</time></trkpt>
 <trkpt lat="35.003" lon="-82.003"><time>2026-11-01T08:00:50.123456789Z</time></trkpt></trkseg>
 </trk></gpx>`
	source, err := objects.WriteRawActivity(t.Context(), teststorage.User(t, client), "road.gpx", ".gpx", []byte(data))
	require.NoError(t, err)

	value, err := gpx.Decode(strings.NewReader(data), source)
	require.NoError(t, err)

	value.Laps = []activity.Lap{{
		StartedAt: value.Summary.StartedAt, EndedAt: value.Summary.EndedAt,
		FirstSample: 0, SampleCount: len(value.Samples), Metrics: activity.Metrics{Provenance: map[string]string{}},
	}}

	value.Events = []activity.Event{{Time: value.Summary.StartedAt, Kind: "timer", Type: "start"}}

	return client, recordings.New(client), source, value
}

func TestPublicationRoundTripAndBoundedQueries(t *testing.T) {
	t.Parallel()
	client, repository, source, value := setup(t)
	id, err := teststorage.PublishRecording(t.Context(), repository, value)
	require.NoError(t, err)

	repeated, err := teststorage.PublishRecording(t.Context(), repository, value)
	require.NoError(t, err)
	require.Equal(t, id, repeated)

	loaded, reference, err := repository.Read(t.Context(), source, id)
	require.NoError(t, err)
	require.Equal(t, value, loaded)
	require.NotEqual(t, source.SHA256, reference.SHA256)
	require.Equal(t, activity.ID(source.UserID, source.SHA256), reference.ID)

	header, _, err := repository.Summary(t.Context(), source, id)
	require.NoError(t, err)
	require.Empty(t, header.Samples)
	require.Empty(t, header.Laps)

	window, err := repository.Samples(t.Context(), source, reference, 1, 2)
	require.NoError(t, err)
	require.Equal(t, value.Samples[1:3], window)

	coordinate, found, err := repository.FirstCoordinate(t.Context(), source, reference)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, recordings.Coordinate{Latitude: 35, Longitude: -82}, coordinate)
	require.NoError(t, activities.NewRepository(client).Save(t.Context(), header, reference))
	activityRow, err := client.Activity.Get(t.Context(), reference.ID)
	require.NoError(t, err)
	require.Equal(t, activity.SportRoadRide, activityRow.Sport)

	parts, err := repository.WithinBounds(t.Context(), source.UserID,
		recordings.Bounds{West: -83, South: 34, East: -81, North: 36})
	require.NoError(t, err)
	require.Len(t, parts, 2, "missing GPS and explicit breaks must not be bridged")
	require.Equal(t, 0, parts[0].FirstSample)
	require.Equal(t, 1, parts[0].LastSample)
	require.Equal(t, 4, parts[1].FirstSample)
	require.Equal(t, 5, parts[1].LastSample)

	assertScalar(t, client, "SELECT count(*) FROM route_parts WHERE ST_NPoints(route) = 2", 2)
	assertScalar(t, client, `SELECT count(*) FROM information_schema.columns
 WHERE table_schema = current_schema() AND data_type IN ('json', 'jsonb', 'ARRAY')`, 0)
	assertScalar(t, client, `SELECT count(*) FROM pg_indexes WHERE schemaname = current_schema()
 AND indexname = 'route_parts_route_gist' AND indexdef LIKE '%USING gist%'`, 1)
	source.UserID = teststorage.User(t, client)
	_, _, err = repository.Summary(t.Context(), source, id)
	require.ErrorIs(t, err, activity.ErrInvalidReference)

	other, err := repository.WithinBounds(t.Context(), source.UserID,
		recordings.Bounds{West: -83, South: 34, East: -81, North: 36})
	require.NoError(t, err)
	require.Empty(t, other)
}

func TestPublicationRollbackAndConcurrentRetry(t *testing.T) {
	t.Parallel()
	client, repository, source, value := setup(t)
	value.Samples[0].Distance = new(-1.0)
	_, err := teststorage.PublishRecording(t.Context(), repository, value)
	require.Error(t, err)

	assertScalar(t, client, "SELECT count(*) FROM recordings", 0)
	assertScalar(t, client, "SELECT count(*) FROM activity_samples", 0)

	value.Samples[0].Distance = nil

	type publication struct {
		id  string
		err error
	}

	results := make(chan publication, 2)

	for range 2 {
		go func() {
			id, err := teststorage.PublishRecording(t.Context(), repository, value)
			results <- publication{id, err}
		}()
	}

	first, second := <-results, <-results
	require.NoError(t, first.err)
	require.NoError(t, second.err)
	require.Equal(t, first.id, second.id)

	assertScalar(t, client, "SELECT count(*) FROM recordings", 1)
	assertScalar(t, client, "SELECT count(*) FROM activity_samples", len(value.Samples))
	_, _, err = repository.Read(t.Context(), source, first.id)
	require.NoError(t, err)

	_, err = client.ExecContext(t.Context(), "UPDATE activity_samples SET power_w = 999 WHERE sample_no = 0")
	require.NoError(t, err)

	_, _, err = repository.Read(t.Context(), source, first.id)
	require.ErrorIs(t, err, activity.ErrInvalidReference)
}

func TestGPSFreeAndInactiveGeometry(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"virtual route", "GPS-free recording"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			client, repository, source, value := setup(t)
			if name == "virtual route" {
				value.SetType(activity.TypeFields{Vocabulary: activity.FormatGPX, Sport: "virtual_ride"})
			} else {
				for index := range value.Samples {
					value.Samples[index].Latitude, value.Samples[index].Longitude = nil, nil
				}
			}
			id, err := teststorage.PublishRecording(t.Context(), repository, value)
			require.NoError(t, err)
			header, reference, err := repository.Summary(t.Context(), source, id)
			require.NoError(t, err)
			summaries := activities.NewRepository(client)
			require.NoError(t, summaries.Save(t.Context(), header, reference))
			parts, err := repository.WithinBounds(t.Context(), source.UserID,
				recordings.Bounds{West: -83, South: 34, East: -81, North: 36})
			require.NoError(t, err)
			require.Empty(t, parts)
			_, found, err := repository.FirstCoordinate(t.Context(), source, reference)
			require.NoError(t, err)
			require.Equal(t, name == "virtual route", found)
			saved, err := summaries.Get(t.Context(), source.UserID, reference.ID)
			require.NoError(t, err)
			require.Equal(t, 123456789, saved.StartedAt.Nanosecond())
			require.Equal(t, 50*time.Second, saved.EndedAt.Sub(*saved.StartedAt))
		})
	}
}

func TestDuplicateSourceKeepsItsSavedRecordingWithoutVersionNumbers(t *testing.T) {
	t.Parallel()
	client, repository, source, value := setup(t)
	id, err := teststorage.PublishRecording(t.Context(), repository, value)
	require.NoError(t, err)
	original, _, err := repository.Read(t.Context(), source, id)
	require.NoError(t, err)
	value.Summary.Title = "A different derived title"
	value.Samples[0].Power = new(999.0)
	repeated, err := teststorage.PublishRecording(t.Context(), repository, value)
	require.NoError(t, err)
	require.Equal(t, id, repeated)
	saved, _, err := repository.Read(t.Context(), source, id)
	require.NoError(t, err)
	require.Equal(t, original, saved)
	assertScalar(t, client, "SELECT count(*) FROM recordings", 1)
	assertScalar(t, client, `SELECT count(*) FROM information_schema.columns
 WHERE table_schema=current_schema() AND table_name IN ('recordings','activities','recording_views','segment_efforts')
 AND column_name IN ('schema_version','parser_version','continuity_version','matching_version','version')`, 0)
}

func assertScalar(t *testing.T, client *ent.Client, query string, expected int) {
	t.Helper()

	rows, err := client.QueryContext(t.Context(), query)
	require.NoError(t, err)
	require.True(t, rows.Next())

	var value int
	require.NoError(t, rows.Scan(&value))
	require.NoError(t, rows.Close())
	require.Equal(t, expected, value)
}

func TestStagedOutputsGateSelectionAndReuseEachCompletedStage(t *testing.T) {
	t.Parallel()
	client, repository, source, value := setup(t)
	value.Summary.Metrics.Distance = nil
	id, err := repository.CreateSamples(t.Context(), value)
	require.NoError(t, err)
	_, _, err = repository.Summary(t.Context(), source, id)
	require.ErrorIs(t, err, activity.ErrInvalidReference)
	reference := incompleteReference(t, client, source, id)
	require.ErrorIs(t, activities.NewRepository(client).Save(t.Context(), value, reference), activity.ErrInvalidReference)
	require.ErrorIs(t, repository.SaveSummary(t.Context(), source, id), activity.ErrIncompleteRecording)
	require.NoError(t, repository.SaveDetail(t.Context(), source, id, activity.SourceMetadata{
		Provider: activity.ProviderStrava, Title: "Linked title", SportType: "Virtual Ride",
	}))
	require.NoError(t, repository.SaveSummary(t.Context(), source, id))
	_, _, err = repository.Summary(t.Context(), source, id)
	require.ErrorIs(t, err, activity.ErrInvalidReference, "route stage still incomplete")
	require.NoError(t, repository.SaveRoute(t.Context(), source, id))
	require.NoError(t, repository.SaveDetail(t.Context(), source, id, activity.SourceMetadata{
		Provider: activity.ProviderStrava, Title: "Must not replace complete detail",
	}))
	require.NoError(t, repository.SaveSummary(t.Context(), source, id))
	require.NoError(t, repository.SaveRoute(t.Context(), source, id))
	complete, reference, err := repository.Read(t.Context(), source, id)
	require.NoError(t, err)
	require.Equal(t, "Linked title", complete.Summary.Title)
	require.NotNil(t, complete.Summary.Metrics.Distance)
	require.Equal(t, value.Samples, complete.Samples)
	require.NoError(t, activities.NewRepository(client).Save(t.Context(), complete, reference))
	assertScalar(t, client, "SELECT count(*) FROM recordings WHERE stage = 4", 1)
	assertScalar(t, client, "SELECT count(*) FROM activity_samples", len(value.Samples))
	assertScalar(t, client, "SELECT count(*) FROM route_parts", 2)
}

// Use the saved header to exercise selection before the recording stages finish.
func incompleteReference(t *testing.T, client *ent.Client, source activity.Import, id string) activity.Reference {
	t.Helper()

	row, err := client.Recording.Get(t.Context(), uuid.MustParse(id))
	require.NoError(t, err)

	return activity.Reference{ID: source.ActivityID(), UserID: source.UserID, RecordingID: row.ID, SHA256: row.Sha256}
}
