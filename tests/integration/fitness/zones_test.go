//go:build integration

package fitness_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	model "github.com/ericbutera/move/internal/fitness"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/fitness"
	"github.com/ericbutera/move/internal/storage/users"
	"github.com/ericbutera/move/internal/testutil/fitfixtures"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestLoadWaitsForConfiguredZonesAndUsesOnlyCyclingSession(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	_, reference := teststorage.NativeSessions(t, client, fitfixtures.Sessions())
	saveLoadProfile(t, client, reference, []int{150, 160, 170, 180})
	repository := fitness.New(client)
	require.ErrorIs(t, repository.SaveLoad(t.Context(), reference), activity.ErrIncompleteRecording)
	require.NoError(t, activities.NewRepository(client).CreateHeartRateZones(t.Context(), reference))
	require.NoError(t, repository.SaveLoad(t.Context(), reference))
	requireZoneLoad(t, client, reference, 50.0/3600*100*0.55*0.55)
	require.NoError(t, repository.SaveLoad(t.Context(), reference))
	requireZoneLoad(t, client, reference, 50.0/3600*100*0.55*0.55)
}

func TestProfileEditsAffectLoadOnlyAfterZoneRebuilding(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	_, reference := teststorage.NativeSessions(t, client, fitfixtures.Sessions())
	saveLoadProfile(t, client, reference, []int{150, 160, 170, 180})
	zones, loads := activities.NewRepository(client), fitness.New(client)
	require.NoError(t, zones.CreateHeartRateZones(t.Context(), reference))
	saveLoadProfile(t, client, reference, []int{100, 110, 120, 130})
	require.NoError(t, loads.SaveLoad(t.Context(), reference))
	requireZoneLoad(t, client, reference, 50.0/3600*100*0.55*0.55)
	require.NoError(t, zones.CreateHeartRateZones(t.Context(), reference))
	require.NoError(t, loads.SaveLoad(t.Context(), reference))
	requireZoneLoad(t, client, reference, 50.0/3600*100*0.95*0.95)
}

func saveLoadProfile(t *testing.T, client *ent.Client, reference activity.Reference, ceilings []int) {
	t.Helper()
	require.NoError(t, users.NewRepository(client).SaveHeartRateProfile(t.Context(), reference.UserID, activity.HeartRateProfile{EffectiveAt: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), Ceilings: ceilings}))
}

func requireZoneLoad(t *testing.T, client *ent.Client, reference activity.Reference, expected float64) {
	t.Helper()
	row, err := client.ActivityLoad.Get(t.Context(), reference.ID)
	require.NoError(t, err)
	require.Equal(t, model.MethodHeartRateZones, row.Method)
	require.InDelta(t, expected, row.TrainingLoad, 1e-10)
}
