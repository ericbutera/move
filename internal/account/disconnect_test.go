package account_test

import (
	"testing"

	"github.com/ericbutera/move/internal/account"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/samber/mo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestDisconnectCommitsLocalDeactivationBeforeGatewayCleanup(t *testing.T) {
	setup := helpers.NewAuthorizationServiceTest(t)
	fixture := setup.Fixture
	store := setup.Repository.Owner(fixture.Owner.ID)
	store.Connection = mo.Some(fixture.Connection)
	other := fixtures.New(fixtures.DefaultSeed + 1).AuthUser(2)
	setup.Repository.Owner(other.ID).Connection = mo.Some(fixture.Connection)
	setup.Gateway.On("Disconnect", mock.Anything, fixture.Owner.PID).Run(func(_ mock.Arguments) {
		assert.Equal(t, 1, setup.Repository.CommittedOperations)
		assert.True(t, store.Connection.IsAbsent())
		assert.True(t, store.Attempt.IsAbsent())
		assert.True(t, store.PendingDisconnect)
	}).Return(nil).Once()

	require.NoError(t, setup.Service.Disconnect(t.Context(), fixture.Owner))

	status, err := setup.Service.Status(t.Context(), fixture.Owner)
	require.NoError(t, err)
	assert.Nil(t, status.Connection)
	assert.False(t, status.Disconnecting)
	assert.True(t, setup.Repository.Owner(other.ID).Connection.IsPresent())
}

func TestFailedGatewayCleanupStaysDeactivatedUntilRetry(t *testing.T) {
	setup := helpers.NewAuthorizationServiceTest(t)
	fixture := setup.Fixture
	setup.Repository.Owner(fixture.Owner.ID).Connection = mo.Some(fixture.Connection)
	setup.Gateway.On("Disconnect", mock.Anything, fixture.Owner.PID).Return(account.ErrGateway).Once()

	require.ErrorIs(t, setup.Service.Disconnect(t.Context(), fixture.Owner), account.ErrGateway)

	status, err := setup.Service.Status(t.Context(), fixture.Owner)
	require.NoError(t, err)
	assert.Nil(t, status.Connection)
	assert.True(t, status.Disconnecting)

	_, err = setup.Service.Connect(t.Context(), fixture.Owner, fixture.Input.BrowserVerifier)
	require.ErrorIs(t, err, account.ErrDisconnecting)

	_, err = setup.Service.Finish(t.Context(), fixture.Owner, fixture.Input)
	require.ErrorIs(t, err, account.ErrAuthorization)

	setup.Gateway.On("Disconnect", mock.Anything, fixture.Owner.PID).Return(nil).Once()
	require.NoError(t, setup.Service.Disconnect(t.Context(), fixture.Owner))
	assert.False(t, setup.Repository.Owner(fixture.Owner.ID).PendingDisconnect)
}

func TestDisconnectStopsBeforeGatewayWhenDeactivationFails(t *testing.T) {
	setup := helpers.NewAuthorizationServiceTest(t)
	fixture := setup.Fixture
	store := setup.Repository.Owner(fixture.Owner.ID)
	store.Connection = mo.Some(fixture.Connection)
	store.DeactivationError = assert.AnError

	require.ErrorIs(t, setup.Service.Disconnect(t.Context(), fixture.Owner), assert.AnError)

	assert.True(t, store.Connection.IsPresent())
	setup.Gateway.AssertNotCalled(t, "Disconnect", mock.Anything, mock.Anything)
}

func TestDisconnectWithoutGatewayStillDeactivatesLocally(t *testing.T) {
	setup := helpers.NewAuthorizationServiceTest(t)
	fixture := setup.Fixture
	setup.Repository.Owner(fixture.Owner.ID).Connection = mo.Some(fixture.Connection)
	service := account.NewService(setup.Repository, nil)

	require.ErrorIs(t, service.Disconnect(t.Context(), fixture.Owner), account.ErrUnavailable)

	store := setup.Repository.Owner(fixture.Owner.ID)
	assert.True(t, store.Connection.IsAbsent())
	assert.True(t, store.PendingDisconnect)
}
