//go:build integration

package segmentviews_test

import (
	"os"
	"testing"

	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
)

func TestActivityAchievementMigrationRequiresExplicitPublication(t *testing.T) {
	t.Parallel()
	connection := teststorage.Connection(t)
	fixture := segmentHistory{client: connection.Client, owner: teststorage.User(t, connection.Client)}
	reference := fixture.record(t, 1, 30, "a")
	fixture.segment(t, "d", reference)
	publishActivityAchievements(t, fixture, reference)
	before := readActivityAchievements(t, fixture, reference)
	provider, err := goose.NewProvider(goose.DialectPostgres, connection.SQLDB,
		os.DirFS("../../../internal/migration/migrations"))
	require.NoError(t, err)
	_, err = provider.ApplyVersion(t.Context(), 202611040011, false)
	require.NoError(t, err)
	_, err = provider.ApplyVersion(t.Context(), 202611040011, true)
	require.NoError(t, err)
	require.Nil(t, readActivityAchievements(t, fixture, reference).AchievementCount)
	publishActivityAchievements(t, fixture, reference)
	after := requireActivityAchievements(t, fixture, reference, 1, 1)
	require.Equal(t, before.AchievementHighlights, after.AchievementHighlights)
}
