package strava_test

import (
	"testing"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/sdk/strava"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthorizationCodeUsesFormEncoding(t *testing.T) {
	setup := newScenario(t, fixtures.StravaAuthorization)
	response, err := setup.client.OauthTokenWithFormdataBodyWithResponse(t.Context(),
		strava.OauthTokenFormdataRequestBody{
			ClientId: fixtures.StravaClientID, ClientSecret: fixtures.StravaClientSecret,
			GrantType: strava.AuthorizationCode, Code: new(fixtures.StravaCode),
		})
	require.NoError(t, err)
	require.NotNil(t, response.JSON200)
	assert.Equal(t, fixtures.StravaAccessToken, response.JSON200.AccessToken)
	assert.Equal(t, fixtures.StravaAthleteID, *response.JSON200.Athlete.Id)
	assert.Equal(t, "/oauth/token", setup.request.URL.Path)
	assert.Equal(t, "application/x-www-form-urlencoded", setup.request.Header.Get("Content-Type"))
	assert.Empty(t, setup.request.Header.Get("Authorization"))
	form := setup.form(t)
	assert.Equal(t, fixtures.StravaClientID, form.Get("client_id"))
	assert.Equal(t, fixtures.StravaClientSecret, form.Get("client_secret"))
	assert.Equal(t, fixtures.StravaCode, form.Get("code"))
	assert.Equal(t, string(strava.AuthorizationCode), form.Get("grant_type"))
}

func TestRefreshReturnsRotatedTokensWithoutAthlete(t *testing.T) {
	setup := newScenario(t, fixtures.StravaRefresh)
	response, err := setup.client.OauthTokenWithFormdataBodyWithResponse(t.Context(),
		strava.OauthTokenFormdataRequestBody{
			ClientId: fixtures.StravaClientID, ClientSecret: fixtures.StravaClientSecret,
			GrantType: strava.RefreshToken, RefreshToken: new(fixtures.StravaRefreshToken),
		})
	require.NoError(t, err)
	require.NotNil(t, response.JSON200)
	assert.Equal(t, fixtures.StravaRotatedAccessToken, response.JSON200.AccessToken)
	assert.Equal(t, fixtures.StravaRotatedRefreshToken, response.JSON200.RefreshToken)
	assert.Nil(t, response.JSON200.Athlete)
	form := setup.form(t)
	assert.Equal(t, string(strava.RefreshToken), form.Get("grant_type"))
	assert.Equal(t, fixtures.StravaRefreshToken, form.Get("refresh_token"))
	assert.Empty(t, form.Get("code"))
}

func TestDeauthorizeUsesRootOAuthPath(t *testing.T) {
	setup := newScenario(t, fixtures.StravaDeauthorization)
	response, err := setup.client.DeauthorizeWithResponse(t.Context(), bearer)
	require.NoError(t, err)
	require.NotNil(t, response.JSON200)
	assert.Equal(t, fixtures.StravaAthleteID, response.JSON200.Id)
	assert.Equal(t, "/oauth/deauthorize", setup.request.URL.Path)
	assert.Equal(t, "Bearer "+fixtures.StravaAccessToken, setup.request.Header.Get("Authorization"))
}
