//go:build integration

package storage

import (
	"fmt"
	"strings"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/storage/database"
	"github.com/ericbutera/move/internal/storage/ent"
)

// DuringQuery injects one concurrent operation at an observed SQL boundary.
func DuringQuery(connection *database.Connection, fragment string, change func()) (*ent.Client, *bool) {
	called := new(false)
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, connection.SQLDB)),
		ent.Debug(), ent.Log(func(values ...any) {
			if !*called && strings.Contains(fmt.Sprint(values...), fragment) {
				*called = true
				change()
			}
		}))
	return client, called
}
