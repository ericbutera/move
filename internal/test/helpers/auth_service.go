package helpers

import (
	"testing"

	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/mock"
)

const OwnerAccessToken = "owner-access-token"

type AuthServiceTest struct {
	Service  *auth.Service
	Identity auth.Identity
	User     auth.User
	Users    *AuthUsersMock
	Verifier *VerifierMock
}

func NewAuthServiceTest(tb testing.TB) *AuthServiceTest {
	tb.Helper()

	factory := fixtures.New(fixtures.DefaultSeed)
	verifier, users := NewVerifierMock(tb), NewAuthUsersMock(tb)

	return &AuthServiceTest{
		Service: auth.NewService(verifier, users), Identity: factory.AuthIdentity(),
		User: factory.AuthUser(1), Users: users, Verifier: verifier,
	}
}

func (setup *AuthServiceTest) ExpectAuthentication() {
	setup.Verifier.On("Verify", mock.Anything, OwnerAccessToken).Return(setup.Identity, nil).Once()
}
