//go:build integration

package recordings_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/stretchr/testify/require"
)

func TestTimingAndContinuityRoundTripUsesSavedPolicyForGeometry(t *testing.T) {
	t.Parallel()

	client, repository, source, value := setup(t)

	start := time.Date(2026, time.November, 1, 13, 0, 0, 0, time.UTC)

	value.Timing = &activity.Timing{
		NativeStartedAt: new(start), NativeEndedAt: new(start),
		StartSource: "fit-session", EndSource: "fit-session-elapsed-v1",
		BoundsConflict: true, ElapsedConflict: true,
	}

	value.Summary.StartedAt, value.Summary.EndedAt = new(start), new(start.Add(30*time.Second))

	value.Summary.Metrics.Elapsed = new(30.0)

	value.Samples = []activity.Sample{
		{Time: new(start), Latitude: new(0.0), Longitude: new(0.0)},
		{Time: new(start.Add(10 * time.Second)), Latitude: new(0.0), Longitude: new(0.0001)},
		{Time: new(start.Add(11 * time.Second)), Latitude: new(0.0), Longitude: new(0.004)},
		{Time: new(start.Add(12 * time.Second)), Latitude: new(0.0), Longitude: new(0.00011)},
		{Time: new(start.Add(22 * time.Second)), Latitude: new(0.0), Longitude: new(0.0002)},
	}

	id, err := repository.CreateSamples(t.Context(), value)
	require.NoError(t, err)
	require.NoError(t, repository.SaveDetail(t.Context(), source, id, activity.SourceMetadata{}))
	require.NoError(t, repository.SaveSummary(t.Context(), source, id))
	require.NoError(t, repository.SaveRoute(t.Context(), source, id))

	loaded, reference, err := repository.Read(t.Context(), source, id)
	require.NoError(t, err)
	require.Equal(t, value.Timing, loaded.Timing)
	require.Equal(t, value.ContinuityVersion, loaded.ContinuityVersion)
	require.Equal(t, value.Samples, loaded.Samples, "raw suspect coordinates and timestamps remain available")
	require.NoError(t, activities.NewRepository(client).Save(t.Context(), loaded, reference))

	parts, err := repository.WithinBounds(t.Context(), source.UserID,
		recordings.Bounds{West: -1, South: -1, East: 1, North: 1})
	require.NoError(t, err)
	require.Len(t, parts, 2)
	require.Equal(t, 0, parts[0].FirstSample)
	require.Equal(t, 1, parts[0].LastSample)
	require.Equal(t, 3, parts[1].FirstSample)
	require.Equal(t, 4, parts[1].LastSample)
	assertScalar(t, client, `SELECT count(*) FROM activity_samples
 WHERE NOT gps_accepted AND continuity_reason='speed'`, 1)
	assertScalar(t, client, "SELECT count(*) FROM activity_samples", 5)
	assertScalar(t, client, `SELECT count(*) FROM information_schema.columns
 WHERE table_schema=current_schema() AND table_name='activities'
 AND column_name IN ('source_uri','original_filename')`, 0)
}

// Test a committed producer decision that differs from today's observation classifier.
func TestSummaryConsumesSavedContinuityWithinTheOutputTransaction(t *testing.T) {
	t.Parallel()

	client, repository, source, value := setup(t)

	value.Summary.Metrics = activity.Metrics{}

	value.Samples = []activity.Sample{
		{Distance: new(0.0), Elevation: new(100.0)},
		{Distance: new(10.0), Elevation: new(110.0)},
		{Distance: new(20.0), Elevation: new(200.0)},
	}

	id, err := repository.CreateSamples(t.Context(), value)
	require.NoError(t, err)
	require.NoError(t, repository.SaveDetail(t.Context(), source, id, activity.SourceMetadata{}))

	_, err = client.ExecContext(t.Context(), `UPDATE activity_samples
 SET metrics_continuous=false, continuity_reason='time-gap', distance_delta_m=NULL
 WHERE recording_id=$1 AND sample_no=2`, id)
	require.NoError(t, err)
	require.NoError(t, repository.SaveSummary(t.Context(), source, id))
	require.NoError(t, repository.SaveRoute(t.Context(), source, id))

	loaded, _, err := repository.Read(t.Context(), source, id)
	require.NoError(t, err)
	require.Equal(t, new(10.0), loaded.Summary.Metrics.Distance)
	require.Equal(t, new(10.0), loaded.Summary.Metrics.Ascent)
	require.Equal(t, value.Samples, loaded.Samples)
}

func TestLegacySummaryUsesSourceBreaksWhenMigratedFlagsHaveNoPolicyVersion(t *testing.T) {
	t.Parallel()

	client, repository, source, value := setup(t)

	value.SchemaVersion, value.ParserVersion, value.ContinuityVersion = 5, 5, 0

	value.Summary.Metrics = activity.Metrics{}

	value.Samples = []activity.Sample{
		{Distance: new(0.0)}, {Distance: new(10.0)}, {Distance: new(100.0), Break: true},
	}

	id, err := repository.CreateSamples(t.Context(), value)
	require.NoError(t, err)
	require.NoError(t, repository.SaveDetail(t.Context(), source, id, activity.SourceMetadata{}))

	_, err = client.ExecContext(t.Context(), `UPDATE activity_samples SET metrics_continuous=true
 WHERE recording_id=$1`, id)
	require.NoError(t, err)
	require.NoError(t, repository.SaveSummary(t.Context(), source, id))
	require.NoError(t, repository.SaveRoute(t.Context(), source, id))

	loaded, _, err := repository.Read(t.Context(), source, id)
	require.NoError(t, err)
	require.Equal(t, new(10.0), loaded.Summary.Metrics.Distance)
	require.Equal(t, "ordered-samples-v1", loaded.Summary.Metrics.Provenance["distance"])
}
