//go:build integration

package fitness_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/fitness"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestLoadAndRepeatedInvalidationPreserveAnUnchangedFitnessState(t *testing.T) {
	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	start := time.Date(2026, time.November, 1, 12, 0, 0, 0, time.UTC)
	reference := saveRide(t, client, owner, start)
	repository := fitness.New(client)
	before := fitnessTuple(t, client, owner)

	require.NoError(t, repository.SaveLoad(t.Context(), reference))
	require.Equal(t, before, fitnessTuple(t, client, owner))
	require.NoError(t, repository.InvalidateOwner(t.Context(), owner))
	require.Equal(t, before, fitnessTuple(t, client, owner))
}

func TestInvalidationMovesTheDirtyBoundaryEarlierAndClearsFailure(t *testing.T) {
	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	start := time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC)
	saveRide(t, client, owner, start)
	require.NoError(t, client.FitnessState.UpdateOneID(owner).
		SetDirtyFrom(start.AddDate(0, 0, 1)).SetLastError("Failed").Exec(t.Context()))

	require.NoError(t, fitness.New(client).InvalidateOwner(t.Context(), owner))
	state, err := client.FitnessState.Get(t.Context(), owner)
	require.NoError(t, err)
	require.NotNil(t, state.DirtyFrom)
	require.True(t, state.DirtyFrom.Equal(start))
	require.Nil(t, state.LastError)
}

func TestRepeatedPublicationDoesNotRewriteACompletedFitnessState(t *testing.T) {
	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	now := time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC)
	repository := fitness.New(client)
	require.NoError(t, repository.Publish(t.Context(), owner, now))
	before := fitnessTuple(t, client, owner)

	require.NoError(t, repository.Publish(t.Context(), owner, now))
	require.Equal(t, before, fitnessTuple(t, client, owner))
}

func fitnessTuple(t *testing.T, client *ent.Client, owner uuid.UUID) string {
	t.Helper()
	rows, err := client.QueryContext(t.Context(), "SELECT ctid::text FROM fitness_state WHERE user_pid=$1", owner)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	require.True(t, rows.Next())
	var result string
	require.NoError(t, rows.Scan(&result))
	require.NoError(t, rows.Err())
	return result
}
