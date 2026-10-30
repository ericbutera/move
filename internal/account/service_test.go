package account_test

import (
	"testing"

	"github.com/ericbutera/move/internal/account"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestConnectSavesBrowserBinding(t *testing.T) {
	setup := helpers.NewAuthorizationServiceTest(t)
	fixture := setup.Fixture

	var state string

	setup.Gateway.On("Connect", mock.Anything, fixture.Owner.PID, mock.AnythingOfType("string")).
		Run(func(args mock.Arguments) { state = args.String(2) }).Return(fixture.Launch, nil).Once()

	result, err := setup.Service.Connect(t.Context(), fixture.Owner, fixture.Input.BrowserVerifier)

	require.NoError(t, err)
	assert.Equal(t, fixture.Launch, result)
	saved := setup.Repository.Owner(fixture.Owner.ID).Attempt.MustGet()
	assert.Equal(t, result.AuthorizationID, saved.AuthorizationID)
	assert.NotEmpty(t, saved.StateHash)
	assert.NotEmpty(t, saved.BrowserHash)
	assert.NotEqual(t, state, saved.StateHash)
	assert.NotEqual(t, fixture.Input.BrowserVerifier, saved.BrowserHash)
}

func TestFinishSavesUserConnection(t *testing.T) {
	setup := helpers.NewAuthorizationServiceTest(t)
	fixture := setup.Fixture
	setup.Gateway.On("Finish", mock.Anything, fixture.Owner.PID, fixture.Input).
		Return(fixture.Connection, nil).Once()

	result, err := setup.Service.Finish(t.Context(), fixture.Owner, fixture.Input)

	require.NoError(t, err)
	assert.Equal(t, fixture.Connection, result)
	saved := setup.Repository.Owner(fixture.Owner.ID)
	assert.Equal(t, fixture.Connection, saved.Connection.MustGet())
	assert.True(t, saved.Attempt.MustGet().Completed)
}

func TestFinishRejectsAnotherBrowser(t *testing.T) {
	setup := helpers.NewAuthorizationServiceTest(t)
	input := setup.Fixture.Input
	input.BrowserVerifier = "different-browser"

	_, err := setup.Service.Finish(t.Context(), setup.Fixture.Owner, input)

	require.ErrorIs(t, err, account.ErrAuthorization)
	setup.Gateway.AssertNotCalled(t, "Finish", mock.Anything, mock.Anything, mock.Anything)
}

func TestFinishRejectsAnotherOwner(t *testing.T) {
	setup := helpers.NewAuthorizationServiceTest(t)
	other := fixtures.New(fixtures.DefaultSeed + 1).AuthUser(2)

	_, err := setup.Service.Finish(t.Context(), other, setup.Fixture.Input)

	require.ErrorIs(t, err, account.ErrAuthorization)
	setup.Gateway.AssertNotCalled(t, "Finish", mock.Anything, mock.Anything, mock.Anything)
	assert.True(t, setup.Repository.Owner(other.ID).Connection.IsAbsent())
}
