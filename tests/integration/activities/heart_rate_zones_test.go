//go:build integration

package activities_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/ericbutera/move/internal/storage/users"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestSavedZonesKeepAppliedSettingsUntilExplicitRebuild(t *testing.T) {
	t.Parallel()
	fixture := newZoneFixture(t)
	require.Equal(t, "pending", fixture.analysis(t, 1).Status.HeartRateZones)
	require.NoError(t, fixture.repository.RecordHeartRateZoneFailure(t.Context(), fixture.reference, "Failed"))
	require.Equal(t, "failed", fixture.analysis(t, 1).Status.HeartRateZones)
	saveZoneProfile(t, fixture, []int{120, 140, 160, 180})
	first := rebuildZones(t, fixture)
	require.Equal(t, "ready", first.Status.HeartRateZones)
	require.Equal(t, 10.0, first.HeartRateZones[0].DurationSeconds)
	require.Equal(t, 20.0, first.HeartRateZones[1].DurationSeconds)
	require.Equal(t, 30.0, first.HeartRateZoneSummary.ClassifiedSeconds)
	require.Equal(t, first, rebuildZones(t, fixture))
	saveZoneProfile(t, fixture, []int{150, 160, 170, 180})
	require.Equal(t, first, fixture.analysis(t, 1), "settings edits do not rewrite completed activity history")
	rebuilt := rebuildZones(t, fixture)
	require.Equal(t, 30.0, rebuilt.HeartRateZones[0].DurationSeconds)
	require.Equal(t, []int{150, 160, 170, 180}, rebuilt.HeartRateZoneSummary.CeilingsBPM)
	saveZoneProfile(t, fixture, nil)
	disabled := rebuildZones(t, fixture)
	require.Equal(t, "unavailable", disabled.Status.HeartRateZones)
	require.Empty(t, disabled.HeartRateZones)
}

func TestZonePublicationCannotRestoreReplacedOrDeletedOutputs(t *testing.T) {
	t.Parallel()
	fixture := newZoneFixture(t)
	require.Equal(t, "unavailable", rebuildZones(t, fixture).Status.HeartRateZones)
	saveZoneProfile(t, fixture, []int{120, 140, 160, 180})
	before := rebuildZones(t, fixture)
	stale := fixture.reference
	stale.SHA256 = strings.Repeat("f", 64)
	require.NoError(t, fixture.repository.CreateHeartRateZones(t.Context(), stale))
	require.Equal(t, before, fixture.analysis(t, 1))
	replacement := fixture.replace(t)
	require.NoError(t, fixture.repository.CreateHeartRateZones(t.Context(), fixture.reference))
	fixture.reference = replacement
	require.Equal(t, "pending", fixture.analysis(t, 1).Status.HeartRateZones)
	require.Equal(t, before.HeartRateZones, rebuildZones(t, fixture).HeartRateZones)
	require.NoError(t, fixture.repository.Delete(t.Context(), fixture.reference.UserID, fixture.reference.ID))
	require.NoError(t, fixture.repository.CreateHeartRateZones(t.Context(), fixture.reference))
}

func newZoneFixture(t *testing.T) analysisFixture {
	t.Helper()
	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	value := recording.New(activity.Import{UserID: owner, SHA256: strings.Repeat("a", 64), RawActivity: "file:///zones.fit"})
	start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	value.Summary = activity.Summary{Title: "Synthetic heart rate", Sport: activity.SportRide, StartedAt: &start}
	for index, bpm := range []float64{120, 140, 140, 160} {
		value.Samples = append(value.Samples, activity.Sample{Time: new(start.Add(time.Duration(index) * 10 * time.Second)), HeartRate: new(bpm)})
	}
	saved, reference := teststorage.CompleteRecording(t, recordings.New(client), value)
	repository := activities.NewRepository(client)
	require.NoError(t, repository.Save(t.Context(), saved, reference))
	return analysisFixture{client: client, repository: repository, reference: reference}
}

func saveZoneProfile(t *testing.T, fixture analysisFixture, ceilings []int) {
	t.Helper()
	require.NoError(t, users.NewRepository(fixture.client).SaveHeartRateProfile(t.Context(), fixture.reference.UserID,
		activity.HeartRateProfile{EffectiveAt: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), Ceilings: ceilings}))
}

func rebuildZones(t *testing.T, fixture analysisFixture) models.ActivityAnalysis {
	t.Helper()
	require.NoError(t, fixture.repository.CreateHeartRateZones(t.Context(), fixture.reference))
	return fixture.analysis(t, 1)
}
