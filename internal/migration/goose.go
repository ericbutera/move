// Package migration owns embedded, versioned PostgreSQL schema changes.
package migration

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
	"github.com/samber/lo"
)

const (
	migrationDirectory = "migrations"
	migrationLockID    = 762923140001
)

//go:embed migrations/*.sql
var migrationFS embed.FS

func provider(db *sql.DB) *goose.Provider {
	migrations := lo.Must(fs.Sub(migrationFS, migrationDirectory))
	locker := lo.Must(lock.NewPostgresSessionLocker(lock.WithLockID(migrationLockID)))

	return lo.Must(goose.NewProvider(goose.DialectPostgres, db, migrations, goose.WithSessionLocker(locker)))
}

func Apply(ctx context.Context, db *sql.DB) error {
	if _, err := provider(db).Up(ctx); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}

	return nil
}

func Status(ctx context.Context, db *sql.DB) ([]*goose.MigrationStatus, error) {
	return provider(db).Status(ctx)
}
