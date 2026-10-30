package api_test

import (
	"net/http"
	"testing"

	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestIdentitySynchronizationMapsProfile(t *testing.T) {
	session := fixtures.New(fixtures.DefaultSeed).AuthSession()
	users := helpers.NewAuthUsersMock(t)
	users.On("Resolve", mock.Anything, session.Identity).Return(session.User, nil).Once()
	server := helpers.APIServer(api.Options{Auth: helpers.Authentication(t, session.Identity, users)})
	response := helpers.ServeRequest(server, helpers.AuthenticatedRequest(t, http.MethodPost, "/api/auth/identity", nil))

	require.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, "no-store", response.Header().Get("Cache-Control"))
	assert.Equal(t, models.NewProfile(session.User), helpers.DecodeJSON[models.Profile](t, response))
	assert.NotContains(t, response.Body.String(), "disabled")
	assert.NotContains(t, response.Body.String(), "\"id\"")
}

func TestCurrentProfilePreservesMissingProfileAsNull(t *testing.T) {
	session := fixtures.New(fixtures.DefaultSeed).AuthSession()
	users := helpers.NewAuthUsersMock(t)
	users.On("Find", mock.Anything, session.Identity).Return(auth.User{}, auth.ErrUnauthenticated).Once()
	server := helpers.APIServer(api.Options{Auth: helpers.Authentication(t, session.Identity, users)})
	response := helpers.ServeRequest(server, helpers.AuthenticatedRequest(t, http.MethodGet, "/api/auth/current", nil))

	require.Equal(t, http.StatusOK, response.Code)
	assert.JSONEq(t, "null", response.Body.String())
	assert.Equal(t, "no-store", response.Header().Get("Cache-Control"))
}

func TestCurrentProfileMapsSavedProfile(t *testing.T) {
	session := fixtures.New(fixtures.DefaultSeed).AuthSession()
	users := helpers.NewAuthUsersMock(t)
	users.On("Find", mock.Anything, session.Identity).Return(session.User, nil).Once()
	server := helpers.APIServer(api.Options{Auth: helpers.Authentication(t, session.Identity, users)})
	response := helpers.ServeRequest(server, helpers.AuthenticatedRequest(t, http.MethodGet, "/api/auth/current", nil))

	require.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, models.NewProfile(session.User), helpers.DecodeJSON[models.Profile](t, response))
}
