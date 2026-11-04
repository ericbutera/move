//go:build integration

package segmentviews_test

import (
	"os"
	"testing"
	"time"

	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
)

func TestAwardMigrationPreservesCurrentFactsAndDropsStaleOutputs(t *testing.T) {
	t.Parallel()

	connection := teststorage.Connection(t)
	fixture := segmentHistory{client: connection.Client, owner: teststorage.User(t, connection.Client)}
	current := fixture.record(t, 1, 30, "a")
	stale := fixture.record(t, 2, 20, "b")
	definition := fixture.segment(t, "d", current, stale)
	before := readAwardFacts(t, fixture.client, definition)
	provider, err := goose.NewProvider(goose.DialectPostgres, connection.SQLDB,
		os.DirFS("../../../internal/migration/migrations"))
	require.NoError(t, err)

	_, err = provider.ApplyVersion(t.Context(), 202611040008, false)
	require.NoError(t, err)
	// Simulate a legacy stale output without invoking the current invalidator.
	require.NoError(t, fixture.client.Activity.UpdateOneID(stale.ID).SetDeletedAt(time.Now()).Exec(t.Context()))
	_, err = provider.ApplyVersion(t.Context(), 202611040008, true)
	require.NoError(t, err)

	require.Equal(t, before[:1], readAwardFacts(t, fixture.client, definition))
	retained, err := fixture.client.Recording.Get(t.Context(), stale.RecordingID)
	require.NoError(t, err)
	require.Equal(t, stale.SHA256, retained.Sha256)
}
