//go:build integration

package recordings_test

import (
	"math"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/activities"
	teststorage "github.com/ericbutera/move/internal/testutil/storage"
	"github.com/stretchr/testify/require"
)

func TestPartialRowsAcrossSQLBatchesPublishOneRouteAndBoundedProgress(t *testing.T) {
	t.Parallel()
	client, repository, source, value := setup(t)
	start := time.Date(2026, time.November, 1, 13, 0, 0, 0, time.UTC)
	value.Samples = []activity.Sample{{
		Time: new(start), Latitude: new(0.0), Longitude: new(0.0), Distance: new(0.0), Speed: new(5.0),
	}}
	for index := 1; index <= 501; index++ {
		instant := start.Add(time.Duration(index) * time.Second)
		value.Samples = append(value.Samples,
			activity.Sample{Time: new(instant), Distance: new(float64(index) * 5)},
			activity.Sample{
				Time: new(instant), Latitude: new(0.0),
				Longitude: new(float64(index) * 5 / (6371008.8 * math.Pi / 180)), Speed: new(5.0),
			})
	}
	value.Laps, value.Events = nil, nil
	value.Summary.Metrics = activity.Metrics{}
	value.Summary.StartedAt, value.Summary.EndedAt = new(start), value.Samples[len(value.Samples)-1].Time
	id, err := teststorage.PublishRecording(t.Context(), repository, value)
	require.NoError(t, err)
	loaded, reference, err := repository.Read(t.Context(), source, id)
	require.NoError(t, err)
	require.Equal(t, value.Samples, loaded.Samples)
	require.Equal(t, new(2505.0), loaded.Summary.Metrics.Distance)
	require.NoError(t, activities.NewRepository(client).Save(t.Context(), loaded, reference))
	assertScalar(t, client, "SELECT count(*) FROM route_parts WHERE ST_NPoints(route)=502", 1)
	assertScalar(t, client, "SELECT gps_previous_sample FROM activity_samples WHERE sample_no=1000", 998)

	window, err := repository.Progress(t.Context(), source, reference, 999, 3)
	require.NoError(t, err)
	require.Len(t, window, 3)
	require.Equal(t, 999, window[0].SampleNo)
	require.Equal(t, new(2500.0), window[0].Meters)
	require.Equal(t, window[0].Meters, window[1].Meters)
	require.Equal(t, new(998), window[1].PreviousSample)
	require.Equal(t, new(2505.0), window[2].Meters)
	empty, err := repository.Progress(t.Context(), source, reference, 2000, 3)
	require.NoError(t, err)
	require.NotNil(t, empty)
	require.Empty(t, empty)
	_, err = repository.Progress(t.Context(), source, reference, 0, 10001)
	require.ErrorIs(t, err, activity.ErrInvalidRecording)
	otherOwner := source
	otherOwner.UserID = teststorage.User(t, client)
	_, err = repository.Progress(t.Context(), otherOwner, reference, 0, 1)
	require.ErrorIs(t, err, activity.ErrInvalidReference)

	_, err = client.ExecContext(t.Context(), "UPDATE activities SET deleted_at=now() WHERE id=$1", reference.ID)
	require.NoError(t, err)
	_, err = repository.Progress(t.Context(), source, reference, 0, 1)
	require.ErrorIs(t, err, activity.ErrInvalidReference)
}

func TestSavedCorrectedProgressDoesNotOverwriteNativeCounterOrTotals(t *testing.T) {
	t.Parallel()
	client, repository, source, value := setup(t)
	start := time.Date(2026, time.November, 1, 13, 0, 0, 0, time.UTC)
	value.Samples = []activity.Sample{
		{Time: new(start), Distance: new(0.0), Speed: new(5.0)},
		{Time: new(start.Add(time.Second)), Distance: new(300.0), Speed: new(5.0)},
		{Time: new(start.Add(2 * time.Second)), Distance: new(305.0), Speed: new(5.0)},
	}
	value.Summary.Metrics = activity.Metrics{Distance: new(305.0), Provenance: map[string]string{"distance": "recorded-session"}}
	value.Laps, value.Events = nil, nil
	id, err := teststorage.PublishRecording(t.Context(), repository, value)
	require.NoError(t, err)
	loaded, reference, err := repository.Read(t.Context(), source, id)
	require.NoError(t, err)
	require.Equal(t, value.Samples, loaded.Samples)
	require.Equal(t, new(305.0), loaded.Summary.Metrics.Distance)
	require.NoError(t, activities.NewRepository(client).Save(t.Context(), loaded, reference))
	points, err := repository.Progress(t.Context(), source, reference, 0, 3)
	require.NoError(t, err)
	require.Equal(t, new(5.0), points[1].Delta)
	require.Equal(t, "speed-estimate", points[1].Source)
	require.Equal(t, new(10.0), points[2].Meters)
	require.True(t, points[2].Estimated)
}

func TestEarlierDraftCannotWriteCurrentProgressUnderAnOldParserIdentity(t *testing.T) {
	t.Parallel()

	_, repository, _, value := setup(t)
	value.SchemaVersion, value.ParserVersion = 7, 7

	_, err := repository.CreateSamples(t.Context(), value)
	require.ErrorIs(t, err, activity.ErrInvalidRecording)
}
