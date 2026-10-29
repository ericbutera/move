package strava_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	"github.com/ericbutera/move/internal/test/fixtures"
	sdk "github.com/ericbutera/move/sdk/strava"
	"github.com/samber/mo"
	"github.com/stretchr/testify/require"
)

type fakeAPI struct {
	credentials integration.Credentials
	source      integration.SourceReference
	cached      mo.Option[integration.SourceReference]
	saved       integration.CaptureBody
}

func (api *fakeAPI) Connection(_ context.Context, _ integration.Scope) (integration.Credentials, error) {
	return api.credentials, nil
}

func (api *fakeAPI) FindCapture(_ context.Context, _ integration.CaptureInput) (mo.Option[integration.SourceReference], error) {
	return api.cached, nil
}

func (api *fakeAPI) SaveCapture(_ context.Context, _ integration.CaptureInput, body integration.CaptureBody) (integration.SourceReference, error) {
	api.saved = body
	api.cached = mo.Some(api.source)

	return api.source, nil
}

type transport func(*http.Request) (*http.Response, error)

func (call transport) RoundTrip(request *http.Request) (*http.Response, error) { return call(request) }

type scenario struct {
	input      integration.CaptureInput
	api        *fakeAPI
	activities *integration.Activities
	detail     fixtures.StravaFixture
	streams    fixtures.StravaFixture
	calls      int
}

func newScenario(tb testing.TB) *scenario {
	tb.Helper()

	factory := fixtures.New(fixtures.DefaultSeed)
	input := factory.StravaCapture()
	setup := &scenario{
		input: input, detail: fixtures.StravaActivity, streams: fixtures.StravaStreams,
		api: &fakeAPI{credentials: factory.StravaCredentials(input.Scope), source: factory.StravaSource(input)},
	}
	client, err := sdk.NewClientWithResponses(fixtures.StravaOrigin,
		sdk.WithHTTPClient(&http.Client{Transport: transport(func(request *http.Request) (*http.Response, error) {
			setup.calls++

			kind := setup.detail
			if strings.HasSuffix(request.URL.Path, "/streams") {
				kind = setup.streams
			}

			return fixtures.StravaResponse(kind), nil
		})}))
	require.NoError(tb, err)

	setup.activities = integration.NewActivities(setup.api, client, fixtures.StravaTime)

	return setup
}
