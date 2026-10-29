package strava

import (
	"context"
	"net/http"

	sdk "github.com/ericbutera/move/sdk/strava"
)

func (activities *Activities) streams(
	ctx context.Context, id int64, token string,
) (*[]byte, CaptureBodyStreamsStatus, error) {
	response, err := activities.provider.GetActivityStreamsWithResponse(ctx, id, &sdk.GetActivityStreamsParams{
		Keys: []sdk.GetActivityStreamsParamsKeys{
			sdk.Time, sdk.Distance, sdk.Latlng, sdk.Altitude, sdk.VelocitySmooth,
			sdk.Heartrate, sdk.Cadence, sdk.Watts, sdk.Temp, sdk.Moving, sdk.GradeSmooth,
		},
		KeyByType: true,
	}, bearer(token))
	if err != nil {
		return nil, Unavailable, providerTransportError(err)
	}

	if response.StatusCode() == http.StatusNotFound {
		return nil, Unavailable, nil
	}

	if response.StatusCode() != http.StatusOK {
		return nil, Unavailable, providerError(response.StatusCode(), response.HTTPResponse.Header, activities.now())
	}

	if response.JSON200 == nil {
		return nil, Unavailable, terminal("Strava streams could not be decoded", invalidSource)
	}

	return new(response.Body), Available, nil
}
