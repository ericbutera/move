//go:build integration

package recordings_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/recordings"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestNativeFITSessionSurvivesStagesAndRetries(t *testing.T) {
	client := teststorage.Client(t)
	native := lumberjack(t, client)
	repository := recordings.New(client)
	saved, reference := teststorage.CompleteRecording(t, repository, native)
	require.Equal(t, native.Sessions, saved.Sessions)
	require.Len(t, saved.Sessions, 1)
	require.Equal(t, 35797, saved.Sessions[0].SampleCount)
	repeated, err := teststorage.PublishRecording(t.Context(), repository, native)
	require.NoError(t, err)
	require.Equal(t, reference.RecordingID.String(), repeated)
	teststorage.RequireRetainedRecording(t, repository, saved, reference)
}

func TestSessionRangesAndMetricsRoundTripWithoutChangingParentIdentity(t *testing.T) {
	t.Parallel()
	client, repository, source, value := setup(t)
	value.Sessions = savedSessionRows(value)
	saved, reference := teststorage.CompleteRecording(t, repository, value)
	require.Equal(t, value.Sessions, saved.Sessions)
	require.Equal(t, source.ActivityID(), reference.ID)
	require.Equal(t, value.Samples, saved.Samples)
	value.SnapshotID = uuid.New()
	replacement, selected := teststorage.CompleteRecording(t, repository, value)
	require.Equal(t, saved.Sessions, replacement.Sessions)
	require.Equal(t, reference.ID, selected.ID)
	teststorage.RequireRetainedRecording(t, repository, saved, reference)
	require.NoError(t, client.Recording.DeleteOneID(selected.RecordingID).Exec(t.Context()))
	assertScalar(t, client, "SELECT count(*) FROM recording_sessions", 2)
}

func TestSessionTamperingInvalidatesTheSavedChecksum(t *testing.T) {
	t.Parallel()
	client, repository, source, value := setup(t)
	value.Sessions = savedSessionRows(value)
	_, reference := teststorage.CompleteRecording(t, repository, value)
	_, err := client.ExecContext(t.Context(), "UPDATE recording_sessions SET timer_seconds=1 WHERE recording_id=$1",
		reference.RecordingID)
	require.NoError(t, err)
	_, _, err = repository.Read(t.Context(), source, reference.RecordingID.String())
	require.ErrorIs(t, err, activity.ErrInvalidReference)
}

func TestInvalidSessionOwnershipCannotPublishSamples(t *testing.T) {
	t.Parallel()
	client, repository, _, value := setup(t)
	value.Sessions = savedSessionRows(value)
	value.Sessions[1].FirstSample = 0
	_, err := repository.CreateSamples(t.Context(), value)
	require.ErrorIs(t, err, activity.ErrInvalidRecording)
	assertScalar(t, client, "SELECT count(*) FROM recordings", 0)
}

func savedSessionRows(value activity.Recording) []activity.Session {
	return []activity.Session{{
		NativeIndex: new(0), NativeFirstLap: new(0), NativeLapCount: new(1),
		Sport: "cycling", Subsport: "mountain", StartedAt: value.Summary.StartedAt, EndedAt: value.Summary.EndedAt,
		SampleCount: 2, LapCount: 1, EventCount: 1,
		Metrics: activity.Metrics{
			Timer: new(0.0), Energy: new(0.0),
			Provenance: map[string]string{"timer": "recorded-session", "energy": "recorded-session"},
		},
	}, {
		NativeIndex: new(1), Sport: "running", Subsport: "generic",
		FirstSample: 2, SampleCount: len(value.Samples) - 2, FirstLap: 1, FirstEvent: 1,
		Metrics: activity.Metrics{Provenance: map[string]string{}},
	}}
}
