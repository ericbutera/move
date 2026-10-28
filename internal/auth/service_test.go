package auth_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	ownerToken = "owner-access-token"
	otherToken = "other-access-token"
)

type fakeVerifier struct{ identities map[string]auth.Identity }

func (verifier fakeVerifier) Verify(_ context.Context, token string) (auth.Identity, error) {
	return verifier.identities[token], nil
}

type fakeUsers struct{ profiles map[string]auth.User }

func (users fakeUsers) Resolve(_ context.Context, identity auth.Identity) (auth.User, error) {
	return users.profiles[identity.Subject], nil
}

func (users fakeUsers) Find(_ context.Context, identity auth.Identity) (auth.User, error) {
	if user, found := users.profiles[identity.Subject]; found {
		return user, nil
	}

	return auth.User{}, auth.ErrUnauthenticated
}

type scenario struct {
	service   *auth.Service
	identity  auth.Identity
	user      auth.User
	otherUser auth.User
}

func newScenario(tb testing.TB, options ...fixtures.UserOption) scenario {
	tb.Helper()

	factory := fixtures.New(fixtures.DefaultSeed)
	identity := factory.AuthIdentity()
	otherIdentity := factory.AuthIdentity()
	user := factory.AuthUser(1, options...)
	otherUser := factory.AuthUser(2)
	verifier := fakeVerifier{identities: map[string]auth.Identity{ownerToken: identity, otherToken: otherIdentity}}
	users := fakeUsers{profiles: map[string]auth.User{identity.Subject: user, otherIdentity.Subject: otherUser}}

	return scenario{service: auth.NewService(verifier, users), identity: identity, user: user, otherUser: otherUser}
}

func TestAccessTokenResolvesItsOwner(t *testing.T) {
	setup := newScenario(t)
	identity, err := setup.service.Authenticate(t.Context(), ownerToken)
	require.NoError(t, err)
	assert.Equal(t, setup.identity, identity)
}

func TestSynchronizationReturnsPersistedProfile(t *testing.T) {
	setup := newScenario(t)
	user, err := setup.service.Synchronize(t.Context(), setup.identity)
	require.NoError(t, err)
	assert.Equal(t, setup.user, user)
}

func TestAccessTokensKeepTheirOwnProfiles(t *testing.T) {
	setup := newScenario(t)
	owner, err := setup.service.Authenticate(t.Context(), ownerToken)
	require.NoError(t, err)
	other, err := setup.service.Authenticate(t.Context(), otherToken)
	require.NoError(t, err)
	current, err := setup.service.CurrentUser(t.Context(), other)
	require.NoError(t, err)
	assert.Equal(t, setup.otherUser.PID, current.MustGet().PID)
	original, err := setup.service.CurrentUser(t.Context(), owner)
	require.NoError(t, err)
	assert.Equal(t, setup.user.PID, original.MustGet().PID)
}

func TestCurrentUserIsAbsentBeforeProfileSynchronization(t *testing.T) {
	setup := newScenario(t)
	identity := fixtures.New(fixtures.DefaultSeed + 1).AuthIdentity()
	current, err := setup.service.CurrentUser(t.Context(), identity)

	require.NoError(t, err)
	assert.True(t, current.IsAbsent())
}

func TestDisabledUserCannotSynchronizeProfile(t *testing.T) {
	setup := newScenario(t, fixtures.WithUserDisabled())
	_, err := setup.service.Synchronize(t.Context(), setup.identity)

	assert.ErrorIs(t, err, auth.ErrAccessDenied)
}

func TestDisabledUserCannotReadCurrentProfile(t *testing.T) {
	setup := newScenario(t, fixtures.WithUserDisabled())
	_, err := setup.service.CurrentUser(t.Context(), setup.identity)

	assert.ErrorIs(t, err, auth.ErrAccessDenied)
}
