//go:build integration

// Package storage provides isolated PostgreSQL schemas for integration tests.
package storage

import (
	"context"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/migration"
	"github.com/ericbutera/move/internal/storage/database"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

// Client isolates each test's schema so publication can exercise real commits and rollbacks.
func Client(t *testing.T) *ent.Client {
	t.Helper()

	return Connection(t).Client
}

// Connection exposes the isolated SQL connection for migration integration cases.
func Connection(t *testing.T) *database.Connection {
	t.Helper()

	databaseURL := os.Getenv("MOVE_TEST_DATABASE_URL")

	require.NotEmpty(t, databaseURL, "run mise run test:integration against the RAM-backed test-postgres service")

	settings, err := pgxpool.ParseConfig(databaseURL)
	require.NoError(t, err)
	require.True(t, strings.HasSuffix(settings.ConnConfig.Database, "_test"), "integration database must end in _test")

	settings.ConnConfig.ConnectTimeout = time.Second
	waitForDatabase(t, settings)
	cleanupContext, cancel := context.WithCancel(context.WithoutCancel(t.Context()))

	t.Cleanup(cancel)

	admin := database.Open(cleanupContext, databaseURL)

	t.Cleanup(func() { require.NoError(t, admin.Close()) })

	namespace := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	identifier := pgx.Identifier{namespace}.Sanitize()
	_, err = admin.SQLDB.ExecContext(t.Context(), "CREATE SCHEMA "+identifier)
	require.NoError(t, err)

	t.Cleanup(func() {
		dropSchema(cleanupContext, t, admin, namespace, identifier)
	})

	target, err := url.Parse(databaseURL)
	require.NoError(t, err)

	parameters := target.Query()
	parameters.Set("search_path", namespace+",public")
	target.RawQuery = parameters.Encode()
	connection := database.Open(cleanupContext, target.String())

	t.Cleanup(func() { require.NoError(t, connection.Close()) })

	migrateSchema(t, connection)

	return connection
}

func dropSchema(ctx context.Context, t *testing.T, connection *database.Connection, namespace, identifier string) {
	t.Helper()

	rows, err := connection.SQLDB.QueryContext(ctx, "SELECT tablename FROM pg_tables WHERE schemaname = $1", namespace)
	require.NoError(t, err)

	defer func() { require.NoError(t, rows.Close()) }()

	tables := []string{}

	for rows.Next() {
		var table string
		require.NoError(t, rows.Scan(&table))

		tables = append(tables, pgx.Identifier{namespace, table}.Sanitize())
	}

	require.NoError(t, rows.Err())

	if len(tables) > 0 {
		_, err = connection.SQLDB.ExecContext(ctx, "DROP TABLE "+strings.Join(tables, ", "))
		require.NoError(t, err)
	}

	_, err = connection.SQLDB.ExecContext(ctx, "DROP SCHEMA "+identifier)
	require.NoError(t, err)
}

func User(t *testing.T, client *ent.Client) uuid.UUID {
	t.Helper()

	id := uuid.New()
	_, err := client.User.Create().SetPid(id).SetName("Recording fixture").
		SetEmail(id.String() + "@example.invalid").SetOidcIssuer(Issuer).SetOidcSubject(id.String()).Save(t.Context())
	require.NoError(t, err)

	return id
}

const Issuer = "https://recordings.example.invalid"

func waitForDatabase(t *testing.T, settings *pgxpool.Config) {
	t.Helper()

	pool, err := pgxpool.NewWithConfig(t.Context(), settings)
	require.NoError(t, err)

	defer pool.Close()

	require.Eventually(t, func() bool { return pool.Ping(t.Context()) == nil }, 20*time.Second, 100*time.Millisecond)
}

// Keep setup off Goose's five-second advisory-lock retry while test bodies overlap.
var schemaMigrations sync.Mutex

func migrateSchema(t *testing.T, connection *database.Connection) {
	t.Helper()

	schemaMigrations.Lock()
	defer schemaMigrations.Unlock()

	require.NoError(t, migration.Apply(t.Context(), connection.SQLDB))
}
