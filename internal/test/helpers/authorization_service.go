package helpers

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/account"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/samber/mo"
	"github.com/stretchr/testify/mock"
)

type AuthorizationServiceTest struct {
	State      string
	Fixture    fixtures.AuthorizationFixture
	Gateway    *AuthorizationGatewayMock
	Repository *AuthorizationRepositoryFake
	Service    *account.Service
}

func NewAuthorizationServiceTest(tb testing.TB) *AuthorizationServiceTest {
	tb.Helper()

	fixture := fixtures.New(fixtures.DefaultSeed).Authorization()
	gateway := NewAuthorizationGatewayMock(tb)
	repository := NewAuthorizationRepositoryFake()
	repository.Owner(fixture.Owner.ID).Attempt = mo.Some(fixture.Attempt)

	return &AuthorizationServiceTest{
		Fixture: fixture, Gateway: gateway, Repository: repository, Service: account.NewService(repository, gateway),
	}
}

func (setup *AuthorizationServiceTest) ExpectConnect() {
	setup.Gateway.On("Connect", mock.Anything, setup.Fixture.Owner.PID, mock.AnythingOfType("string")).
		Run(func(args mock.Arguments) { setup.State = args.String(2) }).Return(setup.Fixture.Launch, nil).Once()
}

func (setup *AuthorizationServiceTest) ExpectedAttempt() account.Attempt {
	return account.Attempt{
		Launch:      setup.Fixture.Launch,
		StateHash:   fixtures.AuthorizationHash(setup.State),
		BrowserHash: fixtures.AuthorizationHash(setup.Fixture.Input.BrowserVerifier),
	}
}

func (setup *AuthorizationServiceTest) ExpectFinish() {
	setup.Gateway.On("Finish", mock.Anything, setup.Fixture.Owner.PID, setup.Fixture.Input).
		Return(setup.Fixture.Connection, nil).Once()
}

func NewConnectedAuthorizationTest(tb testing.TB) *AuthorizationServiceTest {
	tb.Helper()
	setup := NewAuthorizationServiceTest(tb)
	setup.Repository.Owner(setup.Fixture.Owner.ID).Connection = mo.Some(setup.Fixture.Connection)

	return setup
}

func (setup *AuthorizationServiceTest) ExpectDisconnect() *account.Status {
	before := new(account.Status)

	setup.Gateway.On("Disconnect", mock.Anything, setup.Fixture.Owner.PID).
		Run(func(mock.Arguments) {
			*before, _ = setup.Repository.Current(context.Background(), setup.Fixture.Owner)
		}).Return(nil).Once()

	return before
}
