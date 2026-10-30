// Package helpers provides shared synthetic test setup.
package helpers

import (
	"os"
	"testing"

	"github.com/ericbutera/move/internal/migration"
	"github.com/ericbutera/move/internal/storage/database"
	"github.com/stretchr/testify/require"
)

func Database(tb testing.TB) *database.Connection {
	tb.Helper()

	url := os.Getenv("DATABASE_URL")
	require.NotEmpty(tb, url, "inject the disposable test database URL")
	connection := database.Open(tb.Context(), url)
	require.NoError(tb, migration.Apply(tb.Context(), connection.SQLDB))
	tb.Cleanup(func() { require.NoError(tb, connection.Close()) })

	return connection
}
