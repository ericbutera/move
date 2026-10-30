package account_test

import (
	"testing"

	"github.com/ericbutera/move/internal/account"
	accountstore "github.com/ericbutera/move/internal/storage/account"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFailedAuthorizationDoesNotLeaveAPartialLink(t *testing.T) {
	database, owner := helpers.AccountDatabase(t, 0)
	repository := accountstore.NewRepository(database.Client, fixtures.GatewayAppID)
	factory := fixtures.New(fixtures.DefaultSeed)
	attempt := factory.AuthorizationAttempt()
	connection := factory.AuthorizationConnection()

	err := repository.WithOwner(t.Context(), owner, func(store account.AuthorizationStore) error {
		require.NoError(t, store.Save(t.Context(), attempt))
		require.NoError(t, store.Connect(t.Context(), connection))

		return account.ErrGateway
	})
	require.ErrorIs(t, err, account.ErrGateway)
	current, err := repository.Current(t.Context(), owner)
	require.NoError(t, err)
	assert.True(t, current.IsAbsent())
	require.NoError(t, repository.WithOwner(t.Context(), owner, func(store account.AuthorizationStore) error {
		saved, err := store.Load(t.Context())
		require.NoError(t, err)
		assert.True(t, saved.IsAbsent())

		return nil
	}))
}

func TestStravaLinksStayPrivateToOwnerAndApp(t *testing.T) {
	database, owner := helpers.AccountDatabase(t, 0)
	repository := accountstore.NewRepository(database.Client, fixtures.GatewayAppID)
	factory := fixtures.New(fixtures.DefaultSeed)

	require.NoError(t, repository.WithOwner(t.Context(), owner, func(store account.AuthorizationStore) error {
		require.NoError(t, store.Save(t.Context(), factory.AuthorizationAttempt()))

		return store.Connect(t.Context(), factory.AuthorizationConnection())
	}))

	_, other := helpers.AccountDatabase(t, 1)

	otherApp := accountstore.NewRepository(database.Client, fixtures.GatewayAppID+"-other")
	for _, scope := range []struct {
		name       string
		repository *accountstore.Repository
		otherOwner bool
	}{{name: "owner", repository: repository, otherOwner: true}, {name: "app", repository: otherApp}} {
		t.Run(scope.name, func(t *testing.T) {
			target := owner
			if scope.otherOwner {
				target = other
			}

			current, err := scope.repository.Current(t.Context(), target)
			require.NoError(t, err)
			assert.True(t, current.IsAbsent())
			require.NoError(t, scope.repository.WithOwner(t.Context(), target, func(store account.AuthorizationStore) error {
				saved, err := store.Load(t.Context())
				require.NoError(t, err)
				assert.True(t, saved.IsAbsent())

				return nil
			}))
		})
	}
}
