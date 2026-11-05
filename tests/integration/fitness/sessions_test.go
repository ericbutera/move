//go:build integration

package fitness_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/fitness"
	"github.com/ericbutera/move/internal/testutil/fitfixtures"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/stretchr/testify/require"
)

func TestMultisportLoadUsesOnlyTheCyclingLegAndRetriesOnce(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	_, reference := teststorage.NativeSessions(t, client, fitfixtures.Sessions())
	repository := fitness.New(client)
	pending, err := repository.PendingPage(t.Context(), reference.UserID, uuid.Nil)
	require.NoError(t, err)
	require.Equal(t, []activity.Reference{reference}, pending)
	require.NoError(t, repository.SaveLoad(t.Context(), reference))
	require.NoError(t, repository.SaveLoad(t.Context(), reference))
	row, err := client.ActivityLoad.Get(t.Context(), reference.ID)
	require.NoError(t, err)
	require.InDelta(t, 60.25/3600*100*(140.0/180)*(140.0/180), row.TrainingLoad, 1e-9)
	require.Equal(t, "heart-rate-ratio", row.Method)
	pending, err = repository.PendingPage(t.Context(), reference.UserID, uuid.Nil)
	require.NoError(t, err)
	require.Empty(t, pending)
}

func TestMultisportWithoutCyclingDoesNotRemainPending(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	file := fitfixtures.Sessions()
	file.Sessions[0].Sport = typedef.SportSwimming
	_, reference := teststorage.NativeSessions(t, client, file)
	pending, err := fitness.New(client).PendingPage(t.Context(), reference.UserID, uuid.Nil)
	require.NoError(t, err)
	require.Empty(t, pending)
}
