package strava_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/sdk/strava"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestActivityRetainsSportAndOptionalPower(t *testing.T) {
	setup := newScenario(t, fixtures.StravaActivity)
	response, err := setup.client.GetActivityByIdWithResponse(t.Context(), fixtures.StravaActivityID,
		&strava.GetActivityByIdParams{IncludeAllEfforts: new(true)}, bearer)
	require.NoError(t, err)
	require.NotNil(t, response.JSON200)
	assert.Equal(t, fixtures.StravaActivityID, *response.JSON200.Id)
	assert.Equal(t, strava.SportTypeMountainBikeRide, *response.JSON200.SportType)
	assert.Nil(t, response.JSON200.AverageWatts)
	assert.Equal(t, "Bearer "+fixtures.StravaAccessToken, setup.request.Header.Get("Authorization"))
	assert.Equal(t, "/api/v3/activities/9007199254740993", setup.request.URL.Path)
	assert.Equal(t, "true", setup.request.URL.Query().Get("include_all_efforts"))
}

func TestActivityPreservesOriginalResponseForImport(t *testing.T) {
	setup := newScenario(t, fixtures.StravaActivity)
	response, err := setup.client.GetActivityByIdWithResponse(t.Context(), fixtures.StravaActivityID, nil)
	require.NoError(t, err)
	assert.Equal(t, fixtures.StravaBody(fixtures.StravaActivity), response.Body)
}

func TestStreamsPreserveOrderAndMissingSensors(t *testing.T) {
	setup := newScenario(t, fixtures.StravaStreams)
	response, err := setup.client.GetActivityStreamsWithResponse(t.Context(), fixtures.StravaActivityID,
		&strava.GetActivityStreamsParams{
			Keys:      []strava.GetActivityStreamsParamsKeys{strava.Time, strava.Distance, strava.Latlng, strava.Moving},
			KeyByType: true,
		}, bearer)
	require.NoError(t, err)
	require.NotNil(t, response.JSON200)
	require.NotNil(t, response.JSON200.Time)
	assert.Equal(t, []int{0, 2, 7}, *response.JSON200.Time.Data)
	assert.Equal(t, []float32{0, 4.5, 13.25}, *response.JSON200.Distance.Data)
	assert.Equal(t, []bool{true, false, true}, *response.JSON200.Moving.Data)
	assert.Nil(t, response.JSON200.Heartrate)
	assert.Nil(t, response.JSON200.Watts)
	assert.Equal(t, "time,distance,latlng,moving", setup.request.URL.Query().Get("keys"))
	assert.Equal(t, "true", setup.request.URL.Query().Get("key_by_type"))
}

func TestActivityListEncodesWindowAndPage(t *testing.T) {
	setup := newScenario(t, fixtures.StravaActivityList)
	response, err := setup.client.GetLoggedInAthleteActivitiesWithResponse(t.Context(),
		&strava.GetLoggedInAthleteActivitiesParams{
			Before: new(1767398400), After: new(1767225600), Page: new(2), PerPage: new(200),
		}, bearer)
	require.NoError(t, err)
	require.NotNil(t, response.JSON200)
	require.Len(t, *response.JSON200, 1)
	assert.Equal(t, fixtures.StravaActivityID, *(*response.JSON200)[0].Id)
	assert.Equal(t, url.Values{
		"before": {"1767398400"}, "after": {"1767225600"}, "page": {"2"}, "per_page": {"200"},
	}, setup.request.URL.Query())
}

func TestAthleteIdentityUsesProviderID(t *testing.T) {
	setup := newScenario(t, fixtures.StravaAthlete)
	response, err := setup.client.GetLoggedInAthleteWithResponse(t.Context(), bearer)
	require.NoError(t, err)
	require.NotNil(t, response.JSON200)
	assert.Equal(t, fixtures.StravaAthleteID, *response.JSON200.Id)
}

func TestRateLimitPreservesRetryHeaders(t *testing.T) {
	setup := newScenario(t, fixtures.StravaRateLimited)
	response, err := setup.client.GetActivityByIdWithResponse(t.Context(), fixtures.StravaActivityID, nil)
	require.NoError(t, err)
	assert.Equal(t, http.StatusTooManyRequests, response.StatusCode())
	assert.Equal(t, "180", response.HTTPResponse.Header.Get("Retry-After"))
	assert.Equal(t, "200,2000", response.HTTPResponse.Header.Get(fixtures.StravaRateLimitHeader))
	assert.Equal(t, "200,350", response.HTTPResponse.Header.Get(fixtures.StravaRateUsageHeader))
	require.NotNil(t, response.JSON4XX)
	assert.Equal(t, "Rate Limit Exceeded", *response.JSON4XX.Message)
}
