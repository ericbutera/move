package database

import (
	"context"
	"database/sql"
	"errors"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/storage/ent"
	_ "github.com/ericbutera/move/internal/storage/ent/runtime" // Register generated defaults, validators and mutation hooks.
	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/samber/lo"
)

// Connection owns the shared PostgreSQL pool and the Ent client layered over
// it. The pool remains available for infrastructure operations such as
// advisory locks while repositories use generated Ent APIs for CRUD.
type Connection struct {
	Client *ent.Client
	Pool   *pgxpool.Pool
	SQLDB  *sql.DB
}

func Open(ctx context.Context, databaseURL string) *Connection {
	poolConfig := lo.Must(pgxpool.ParseConfig(databaseURL))

	poolConfig.ConnConfig.Tracer = otelpgx.NewTracer()

	pool := lo.Must(pgxpool.NewWithConfig(ctx, poolConfig))
	lo.Must0(otelpgx.RecordStats(pool))
	lo.Must0(pool.Ping(ctx))

	sqlDB := stdlib.OpenDBFromPool(pool)
	driver := entsql.OpenDB(dialect.Postgres, sqlDB)
	client := ent.NewClient(ent.Driver(driver))

	return &Connection{Client: client, Pool: pool, SQLDB: sqlDB}
}

func (connection *Connection) Close() error {
	err := errors.Join(connection.Client.Close(), connection.SQLDB.Close())
	connection.Pool.Close()

	return err
}
