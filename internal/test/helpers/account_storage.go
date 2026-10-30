package helpers

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/storage/database"
	"github.com/ericbutera/move/internal/storage/ent/gatewayconnection"
	"github.com/ericbutera/move/internal/storage/ent/stravauserauthorization"
	"github.com/ericbutera/move/internal/storage/users"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/require"
)

func AccountDatabase(tb testing.TB, seedOffset uint64) (*database.Connection, auth.User) {
	tb.Helper()
	connection := Database(tb)
	factory := fixtures.New(fixtures.DefaultSeed + seedOffset)
	identity := factory.AuthIdentity()
	identity.Subject = "account/" + tb.Name() + "/" + identity.Subject
	owner, err := users.NewRepository(connection.Client).Resolve(tb.Context(), identity)
	require.NoError(tb, err)
	tb.Cleanup(func() {
		ctx := context.WithoutCancel(tb.Context())
		_, err := connection.Client.StravaUserAuthorization.Delete().
			Where(stravauserauthorization.OwnerIDEQ(owner.ID)).Exec(ctx)
		require.NoError(tb, err)
		_, err = connection.Client.GatewayConnection.Delete().Where(gatewayconnection.OwnerIDEQ(owner.ID)).Exec(ctx)
		require.NoError(tb, err)
		require.NoError(tb, connection.Client.User.DeleteOneID(owner.ID).Exec(ctx))
	})

	return connection, owner
}
