package strava_test

import (
	"testing"
	"time"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/temporal"
)

func TestCaptureRetainsOriginalSources(t *testing.T) {
	setup := newScenario(t)
	source, err := setup.activities.Capture(t.Context(), setup.input)
	require.NoError(t, err)
	assert.Equal(t, setup.api.source, source)
	assert.Equal(t, fixtures.StravaBody(fixtures.StravaActivity), setup.api.saved.ActivityBody)
	assert.Equal(t, fixtures.StravaBody(fixtures.StravaStreams), *setup.api.saved.StreamsBody)
	assert.Equal(t, integration.Available, setup.api.saved.StreamsStatus)
}

func TestCaptureReusesRetainedSource(t *testing.T) {
	setup := newScenario(t)
	_, err := setup.activities.Capture(t.Context(), setup.input)
	require.NoError(t, err)
	source, err := setup.activities.Capture(t.Context(), setup.input)
	require.NoError(t, err)
	assert.Equal(t, setup.api.source, source)
	assert.Equal(t, 2, setup.calls)
}

func TestManualCaptureSkipsStreams(t *testing.T) {
	setup := newScenario(t)
	setup.detail = fixtures.StravaManual
	_, err := setup.activities.Capture(t.Context(), setup.input)
	require.NoError(t, err)
	assert.Equal(t, 1, setup.calls)
	assert.Equal(t, integration.Manual, setup.api.saved.StreamsStatus)
	assert.Nil(t, setup.api.saved.StreamsBody)
}

func TestMissingStreamsRemainUnavailable(t *testing.T) {
	setup := newScenario(t)
	setup.streams = fixtures.StravaMissingStreams
	_, err := setup.activities.Capture(t.Context(), setup.input)
	require.NoError(t, err)
	assert.Equal(t, integration.Unavailable, setup.api.saved.StreamsStatus)
	assert.Nil(t, setup.api.saved.StreamsBody)
}

func TestCaptureRejectsForeignConnection(t *testing.T) {
	setup := newScenario(t)
	setup.api.credentials.OwnerID = uuid.Nil
	_, err := setup.activities.Capture(t.Context(), setup.input)

	var failure *temporal.ApplicationError
	require.ErrorAs(t, err, &failure)
	assert.True(t, failure.NonRetryable())
	assert.Zero(t, setup.calls)
}

func TestRateLimitUsesProviderRetryDelay(t *testing.T) {
	setup := newScenario(t)
	setup.detail = fixtures.StravaRateLimited
	_, err := setup.activities.Capture(t.Context(), setup.input)

	var failure *temporal.ApplicationError
	require.ErrorAs(t, err, &failure)
	assert.False(t, failure.NonRetryable())
	assert.Equal(t, 3*time.Minute, failure.NextRetryDelay())
}

func TestPageReturnsProviderActivityIDs(t *testing.T) {
	setup := newScenario(t)
	setup.detail = fixtures.StravaActivityList
	ids, err := setup.activities.Page(t.Context(), integration.PageInput{Scope: setup.input.Scope, After: fixtures.StravaTime().Add(-24 * time.Hour).Unix(), Before: fixtures.StravaTime().Add(24 * time.Hour).Unix(), Page: 1, Size: integration.DefaultPageSize})
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.StravaActivityID}, ids)
}

func TestDailyQuotaWaitsForUTCReset(t *testing.T) {
	setup := newScenario(t)
	setup.detail = fixtures.StravaDailyLimited
	_, err := setup.activities.Capture(t.Context(), setup.input)

	var failure *temporal.ApplicationError
	require.ErrorAs(t, err, &failure)
	assert.Equal(t, 12*time.Hour, failure.NextRetryDelay())
}
