//go:build integration

package fitness_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/fitness"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

func TestLoadPublicationLocksItsRecordingBeforeTheActivity(t *testing.T) {
	t.Parallel()

	connection := teststorage.Connection(t)
	reference := saveRide(t, connection.Client, teststorage.User(t, connection.Client), time.Now().UTC())
	measured, called := teststorage.DuringQuery(connection, `FROM "activities"`, func() {
		requireRecordingLocked(t, connection.Client, reference)
	})
	require.NoError(t, fitness.New(measured).SaveLoad(t.Context(), reference))
	require.True(t, *called)

	load, err := connection.Client.ActivityLoad.Get(t.Context(), reference.ID)
	require.NoError(t, err)
	require.Equal(t, reference.RecordingID, load.RecordingID)
	require.Equal(t, 56.25, load.TrainingLoad)
}

func requireRecordingLocked(t *testing.T, client *ent.Client, reference activity.Reference) {
	t.Helper()

	contender, err := client.Tx(t.Context())
	require.NoError(t, err)
	defer func() { require.NoError(t, contender.Rollback()) }()
	_, err = contender.ExecContext(t.Context(), "SELECT id FROM recordings WHERE id=$1 FOR UPDATE NOWAIT",
		reference.RecordingID)
	var failure *pgconn.PgError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, "55P03", failure.Code)
}

func TestLoadPublicationRejectsAnAlteredRecordingChecksum(t *testing.T) {
	t.Parallel()

	client := teststorage.Client(t)
	reference := saveRide(t, client, teststorage.User(t, client), time.Now().UTC())
	_, err := client.ExecContext(t.Context(), "UPDATE recordings SET sha256=repeat('f',64) WHERE id=$1", reference.RecordingID)
	require.NoError(t, err)
	require.NoError(t, fitness.New(client).SaveLoad(t.Context(), reference))

	count, err := client.ActivityLoad.Query().Count(t.Context())
	require.NoError(t, err)
	require.Zero(t, count)
}
