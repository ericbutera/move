//go:build integration

package tenancy_test

import (
	"testing"

	"github.com/ericbutera/move/internal/auth"
	stravastorage "github.com/ericbutera/move/internal/integrations/strava/account/storage"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/users"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestStravaConnectionsBindBothMoveAccountAndApplication(t *testing.T) {
	t.Parallel()
	fixture := newTenantPair(t)
	profiles := users.NewRepository(fixture.client)
	repository := stravastorage.NewRepository(fixture.client, "move")
	accounts := make([]auth.User, 0, 2)
	for index, tenant := range []tenantActivity{fixture.left, fixture.right} {
		profile, err := profiles.Find(t.Context(), auth.Identity{Issuer: teststorage.Issuer, Subject: tenant.reference.UserID.String()})
		require.NoError(t, err)
		accounts = append(accounts, profile)
		require.NoError(t, fixture.client.StravaConnection.ConnectUser(t.Context(), ent.StravaConnection{UserID: profile.ID, AppID: "move", LinkID: uuid.New(), ConnectionID: uuid.New(), AthleteID: int64(index + 1), Generation: 1}))
		status, err := repository.Current(t.Context(), profile)
		require.NoError(t, err)
		require.Equal(t, int64(index+1), status.Connection.AthleteID)
		hidden, err := stravastorage.NewRepository(fixture.client, "another-app").Current(t.Context(), profile)
		require.NoError(t, err)
		require.Nil(t, hidden.Connection)
	}
	require.NoError(t, fixture.client.StravaConnection.DeleteForUser(t.Context(), "another-app", accounts[0].ID))
	require.NoError(t, fixture.client.StravaConnection.DeleteForUser(t.Context(), "move", accounts[0].ID))
	retained, err := repository.Current(t.Context(), accounts[1])
	require.NoError(t, err)
	require.Equal(t, int64(2), retained.Connection.AthleteID)
}

func TestOIDCSubjectDoesNotIdentifyAnAccountWithoutItsIssuer(t *testing.T) {
	t.Parallel()
	fixture := newTenantPair(t)
	repository := users.NewRepository(fixture.client)
	original, err := repository.Find(t.Context(), auth.Identity{Issuer: teststorage.Issuer, Subject: fixture.left.reference.UserID.String()})
	require.NoError(t, err)
	other, err := repository.Resolve(t.Context(), auth.Identity{Issuer: "https://other-issuer.example.invalid", Subject: fixture.left.reference.UserID.String(), Email: "other-issuer@example.invalid", Name: "Different account"})
	require.NoError(t, err)
	require.NotEqual(t, original.PID, other.PID)
	require.NotEqual(t, original.ID, other.ID)
}
