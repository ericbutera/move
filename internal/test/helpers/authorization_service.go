package helpers

import (
	"testing"

	"github.com/ericbutera/move/internal/account"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/samber/mo"
)

type AuthorizationServiceTest struct {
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
