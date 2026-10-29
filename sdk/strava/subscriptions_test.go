package strava_test

import (
	"net/http"
	"testing"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/sdk/strava"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateSubscriptionUsesFormEncoding(t *testing.T) {
	setup := newScenario(t, fixtures.StravaSubscription)
	response, err := setup.client.CreatePushSubscriptionWithFormdataBodyWithResponse(t.Context(),
		strava.CreatePushSubscriptionFormdataRequestBody{
			ClientId: fixtures.StravaClientID, ClientSecret: fixtures.StravaClientSecret,
			CallbackUrl: fixtures.StravaCallback, VerifyToken: fixtures.StravaVerifyToken,
		})
	require.NoError(t, err)
	require.NotNil(t, response.JSON201)
	assert.Equal(t, http.StatusCreated, response.StatusCode())
	assert.Equal(t, fixtures.StravaSubscriptionID, response.JSON201.Id)
	assert.Equal(t, "/api/v3/push_subscriptions", setup.request.URL.Path)
	assert.Equal(t, "application/x-www-form-urlencoded", setup.request.Header.Get("Content-Type"))
	form := setup.form(t)
	assert.Equal(t, fixtures.StravaClientSecret, form.Get("client_secret"))
	assert.Equal(t, fixtures.StravaCallback, form.Get("callback_url"))
	assert.Equal(t, fixtures.StravaVerifyToken, form.Get("verify_token"))
}

func TestListSubscriptionsUsesApplicationCredentials(t *testing.T) {
	setup := newScenario(t, fixtures.StravaSubscriptions)
	response, err := setup.client.ListPushSubscriptionsWithResponse(t.Context(),
		&strava.ListPushSubscriptionsParams{ClientId: fixtures.StravaClientID, ClientSecret: fixtures.StravaClientSecret})
	require.NoError(t, err)
	require.NotNil(t, response.JSON200)
	require.Len(t, *response.JSON200, 1)
	assert.Equal(t, fixtures.StravaSubscriptionID, (*response.JSON200)[0].Id)
	assert.Equal(t, fixtures.StravaClientID, setup.request.URL.Query().Get("client_id"))
	assert.Equal(t, fixtures.StravaClientSecret, setup.request.URL.Query().Get("client_secret"))
}

func TestDeleteSubscriptionReturnsNoContent(t *testing.T) {
	setup := newScenario(t, fixtures.StravaDeleted)
	response, err := setup.client.DeletePushSubscriptionWithResponse(t.Context(), fixtures.StravaSubscriptionID,
		&strava.DeletePushSubscriptionParams{ClientId: fixtures.StravaClientID, ClientSecret: fixtures.StravaClientSecret})
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, response.StatusCode())
	assert.Equal(t, http.MethodDelete, setup.request.Method)
	assert.Equal(t, "/api/v3/push_subscriptions/41", setup.request.URL.Path)
	assert.Equal(t, fixtures.StravaClientSecret, setup.request.URL.Query().Get("client_secret"))
}
