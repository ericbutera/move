package account_test

import (
	"testing"

	helpers "github.com/ericbutera/move/internal/test/helpers/integrations/strava"
	"github.com/stretchr/testify/assert"
)

func TestConnectReturnsTheAuthorizationLaunch(t *testing.T) {
	setup := helpers.NewAuthorizationServiceTest(t)
	setup.ExpectConnect()
	result, _ := setup.Service.Connect(t.Context(), setup.Fixture.User, setup.Fixture.Input.BrowserVerifier)
	assert.Equal(t, setup.Fixture.Launch, result)
}

func TestConnectSavesHashedBrowserAndStateBindings(t *testing.T) {
	setup := helpers.NewAuthorizationServiceTest(t)
	setup.ExpectConnect()
	_, _ = setup.Service.Connect(t.Context(), setup.Fixture.User, setup.Fixture.Input.BrowserVerifier)
	saved := setup.Repository.User(setup.Fixture.User.ID).Attempt.MustGet()
	assert.Equal(t, setup.ExpectedAttempt(), saved)
}

func TestFinishReturnsTheConfirmedConnection(t *testing.T) {
	setup := helpers.NewAuthorizationServiceTest(t)
	setup.ExpectFinish()
	result, _ := setup.Service.Finish(t.Context(), setup.Fixture.User, setup.Fixture.Input)
	assert.Equal(t, setup.Fixture.Connection, result)
}

func TestFinishSavesTheUsersConfirmedConnection(t *testing.T) {
	setup := helpers.NewAuthorizationServiceTest(t)
	setup.ExpectFinish()
	_, _ = setup.Service.Finish(t.Context(), setup.Fixture.User, setup.Fixture.Input)
	assert.Equal(t, setup.Fixture.Connection, setup.Repository.User(setup.Fixture.User.ID).Connection.MustGet())
}

func TestFinishCompletesTheBrowserAttempt(t *testing.T) {
	setup := helpers.NewAuthorizationServiceTest(t)
	setup.ExpectFinish()
	_, _ = setup.Service.Finish(t.Context(), setup.Fixture.User, setup.Fixture.Input)
	assert.True(t, setup.Repository.User(setup.Fixture.User.ID).Attempt.MustGet().Completed)
}
