package helpers

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/mock"
)

type AuthUsersMock struct {
	mock.Mock

	tb testing.TB
}

func NewAuthUsersMock(tb testing.TB) *AuthUsersMock {
	tb.Helper()
	users := &AuthUsersMock{tb: tb}
	users.Test(tb)
	tb.Cleanup(func() { users.AssertExpectations(tb) })

	return users
}

func (users *AuthUsersMock) Find(ctx context.Context, identity auth.Identity) (auth.User, error) {
	result := users.Called(ctx, identity)

	return mockResult[auth.User](users.tb, result), result.Error(1)
}

func (users *AuthUsersMock) Resolve(ctx context.Context, identity auth.Identity) (auth.User, error) {
	result := users.Called(ctx, identity)

	return mockResult[auth.User](users.tb, result), result.Error(1)
}

type VerifierMock struct {
	mock.Mock

	tb testing.TB
}

func NewVerifierMock(tb testing.TB) *VerifierMock {
	tb.Helper()
	verifier := &VerifierMock{tb: tb}
	verifier.Test(tb)
	tb.Cleanup(func() { verifier.AssertExpectations(tb) })

	return verifier
}

func (verifier *VerifierMock) Verify(ctx context.Context, token string) (auth.Identity, error) {
	result := verifier.Called(ctx, token)

	return mockResult[auth.Identity](verifier.tb, result), result.Error(1)
}

func Authentication(tb testing.TB, identity auth.Identity, users auth.Users) *auth.Service {
	tb.Helper()
	verifier := NewVerifierMock(tb)
	verifier.On("Verify", mock.Anything, fixtures.AccessToken).Return(identity, nil).Once()

	return auth.NewService(verifier, users)
}
