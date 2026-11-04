//go:build integration

package users_test

import (
	"testing"

	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/storage/users"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestUnitPreferencePersistsAcrossIdentitySyncAndIsOwnerScoped(t *testing.T) {
	t.Parallel()

	client := teststorage.Client(t)
	owner, other := teststorage.User(t, client), teststorage.User(t, client)
	repository := users.NewRepository(client)
	for _, units := range []string{"metric", "mixed", "imperial"} {
		saved, err := repository.SetUnitSystem(t.Context(), owner, units)
		require.NoError(t, err)
		require.Equal(t, units, saved.UnitSystem)
		synchronized, err := repository.Resolve(t.Context(), identity(owner))
		require.NoError(t, err)
		require.Equal(t, units, synchronized.UnitSystem)
		unchanged, err := repository.Find(t.Context(), identity(other))
		require.NoError(t, err)
		require.Equal(t, "imperial", unchanged.UnitSystem)
	}

	_, err := repository.SetUnitSystem(t.Context(), uuid.New(), "metric")
	require.ErrorIs(t, err, auth.ErrUnauthenticated)
	_, err = repository.SetUnitSystem(t.Context(), owner, "nautical")
	require.Error(t, err)
}

func identity(owner uuid.UUID) auth.Identity {
	return auth.Identity{Issuer: teststorage.Issuer, Subject: owner.String(), Email: owner.String() + "@example.invalid", Name: "Updated name"}
}
