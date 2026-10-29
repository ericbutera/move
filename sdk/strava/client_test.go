package strava_test

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/sdk/strava"
	"github.com/stretchr/testify/require"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (transport roundTrip) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

type scenario struct {
	client  *strava.ClientWithResponses
	request *http.Request
	body    []byte
}

func newScenario(tb testing.TB, fixture fixtures.StravaFixture) *scenario {
	tb.Helper()

	setup := &scenario{}
	transport := roundTrip(func(request *http.Request) (*http.Response, error) {
		setup.request = request

		if request.Body != nil {
			defer func() { require.NoError(tb, request.Body.Close()) }()

			body, err := io.ReadAll(request.Body)
			require.NoError(tb, err)

			setup.body = body
		}

		return fixtures.StravaResponse(fixture), nil
	})
	client, err := strava.NewClientWithResponses(fixtures.StravaOrigin,
		strava.WithHTTPClient(&http.Client{Transport: transport}))
	require.NoError(tb, err)

	setup.client = client

	return setup
}

func bearer(_ context.Context, request *http.Request) error {
	request.Header.Set("Authorization", "Bearer "+fixtures.StravaAccessToken)

	return nil
}

func (setup *scenario) form(tb testing.TB) url.Values {
	tb.Helper()

	values, err := url.ParseQuery(string(setup.body))
	require.NoError(tb, err)

	return values
}
