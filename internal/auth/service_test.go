package auth_test

import (
	"testing"

	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestAccessTokenResolvesItsUser(t *testing.T) {
	setup := helpers.NewAuthServiceTest(t)
	setup.ExpectAuthentication()
	identity, _ := setup.Service.Authenticate(t.Context(), helpers.UserAccessToken)
	assert.Equal(t, setup.Identity, identity)
}

func TestSynchronizationReturnsPersistedProfile(t *testing.T) {
	setup := helpers.NewAuthServiceTest(t)
	setup.Users.On("Resolve", mock.Anything, setup.Identity).Return(setup.User, nil).Once()
	user, _ := setup.Service.Synchronize(t.Context(), setup.Identity)
	assert.Equal(t, setup.User, user)
}

func TestCurrentUserReturnsTheUsersSavedProfile(t *testing.T) {
	setup := helpers.NewAuthServiceTest(t)
	setup.Users.On("Find", mock.Anything, setup.Identity).Return(setup.User, nil).Once()
	current, _ := setup.Service.CurrentUser(t.Context(), setup.Identity)
	assert.Equal(t, setup.User, current.MustGet())
}
