package account_test

import (
	"testing"

	"github.com/ericbutera/move/internal/account"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
)

func TestDisconnectDeactivatesTheLocalConnectionBeforeGatewayCleanup(t *testing.T) {
	setup := helpers.NewConnectedAuthorizationTest(t)
	before := setup.ExpectDisconnect()
	_ = setup.Service.Disconnect(t.Context(), setup.Fixture.Owner)
	assert.Equal(t, account.Status{Disconnecting: true}, *before)
}

func TestDisconnectFinishesWithNoPendingCleanup(t *testing.T) {
	setup := helpers.NewConnectedAuthorizationTest(t)
	setup.ExpectDisconnect()
	_ = setup.Service.Disconnect(t.Context(), setup.Fixture.Owner)
	status, _ := setup.Service.Status(t.Context(), setup.Fixture.Owner)
	assert.Equal(t, account.Status{Available: true}, status)
}
