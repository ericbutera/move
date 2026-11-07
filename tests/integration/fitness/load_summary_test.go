//go:build integration

package fitness_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	fitnessmodel "github.com/ericbutera/move/internal/fitness"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/fitness"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestActivitySummariesReadLoadOnlyAfterPublication(t *testing.T) {
	t.Parallel()

	client := teststorage.Client(t)
	reference := saveRide(t, client, teststorage.User(t, client), time.Now().UTC())
	requireSummaryLoad(t, client, reference, nil)
	require.NoError(t, fitness.New(client).SaveLoad(t.Context(), reference))
	requireSummaryLoad(t, client, reference, new(56.25))
	require.NoError(t, client.ActivityLoad.UpdateOneID(reference.ID).SetTrainingLoad(73.25).Exec(t.Context()))
	requireSummaryLoad(t, client, reference, new(73.25))
}

func TestActivitySummaryDoesNotExposeOtherOwnerOrStaleLoad(t *testing.T) {
	t.Parallel()

	client := teststorage.Client(t)
	reference := saveRide(t, client, teststorage.User(t, client), time.Now().UTC())
	require.NoError(t, fitness.New(client).SaveLoad(t.Context(), reference))
	require.NoError(t, client.ActivityLoad.UpdateOneID(reference.ID).SetRecordingSha256("changed").Exec(t.Context()))
	requireSummaryLoad(t, client, reference, nil)
	_, err := client.ExecContext(t.Context(),
		"UPDATE activity_loads SET recording_sha256=$1,user_pid=$2 WHERE activity_id=$3",
		reference.SHA256, teststorage.User(t, client), reference.ID)
	require.NoError(t, err)
	requireSummaryLoad(t, client, reference, nil)
}

func TestSportEditsClearTheDisplayedLoad(t *testing.T) {
	t.Parallel()

	client := teststorage.Client(t)
	reference := saveRide(t, client, teststorage.User(t, client), time.Now().UTC())
	require.NoError(t, fitness.New(client).SaveLoad(t.Context(), reference))
	_, err := activities.NewRepository(client).Update(t.Context(), reference.UserID, models.UpdateActivityRequest{
		ID: reference.ID, Body: models.ActivityPatch{Sport: new(models.SportFilter(activity.SportRun))},
	})
	require.NoError(t, err)
	requireSummaryLoad(t, client, reference, nil)
}

func requireSummaryLoad(t *testing.T, client *ent.Client, reference activity.Reference, expected *float64) {
	t.Helper()

	repository := activities.NewRepository(client)
	detail, err := repository.Get(t.Context(), reference.UserID, reference.ID)
	require.NoError(t, err)
	request, err := (models.ActivityListRequest{Page: 1, PerPage: 10}).Prepare()
	require.NoError(t, err)
	page, err := repository.FindPage(t.Context(), reference.UserID, request)
	require.NoError(t, err)
	require.Len(t, page, 1)

	method := ""
	if expected != nil {
		method = fitnessmodel.MethodHeartRateRatio
	}

	for _, summary := range []activity.Saved{detail, page[0]} {
		require.Equal(t, expected, summary.RelativeEffort)
		require.Equal(t, method, summary.RelativeEffortMethod)
	}
}
