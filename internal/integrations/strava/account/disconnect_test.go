package account_test

import (
	"testing"

	"github.com/ericbutera/move/internal/integrations/strava/account"
	helpers "github.com/ericbutera/move/internal/test/helpers/integrations/strava"
	"github.com/stretchr/testify/assert"
)

func TestDisconnectDeactivatesTheLocalConnectionBeforeIntegrationCleanup(t *testing.T) {
	setup := helpers.NewConnectedAuthorizationTest(t)
	before := setup.ExpectDisconnect()
	_ = setup.Service.Disconnect(t.Context(), setup.Fixture.User)
	assert.Equal(t, account.Status{Disconnecting: true}, *before)
}

func TestDisconnectFinishesWithNoPendingCleanup(t *testing.T) {
	setup := helpers.NewConnectedAuthorizationTest(t)
	setup.ExpectDisconnect()
	_ = setup.Service.Disconnect(t.Context(), setup.Fixture.User)
	status, _ := setup.Service.Status(t.Context(), setup.Fixture.User)
	assert.Equal(t, account.Status{Available: true}, status)
}
