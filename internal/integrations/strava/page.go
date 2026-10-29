package strava

import (
	"context"
	"net/http"

	sdk "github.com/ericbutera/move/sdk/strava"
	"github.com/samber/lo"
)

func (activities *Activities) Page(ctx context.Context, input PageInput) ([]int64, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	if input.Page < 1 || input.Size < 1 || input.Size > MaxPageSize || input.After < 0 || input.Before <= input.After {
		return nil, terminal("Strava page requires bounded size and date window", invalidInput)
	}

	credentials, err := activities.connection(ctx, input.Scope)
	if err != nil {
		return nil, err
	}

	response, err := activities.provider.GetLoggedInAthleteActivitiesWithResponse(ctx,
		&sdk.GetLoggedInAthleteActivitiesParams{
			After: new(int(input.After)), Before: new(int(input.Before)), Page: new(input.Page), PerPage: new(input.Size),
		}, bearer(credentials.AccessToken))
	if err != nil {
		return nil, providerTransportError(err)
	}

	if response.StatusCode() != http.StatusOK {
		return nil, providerError(response.StatusCode(), response.HTTPResponse.Header, activities.now())
	}

	if response.JSON200 == nil || len(*response.JSON200) > input.Size {
		return nil, terminal("Strava returned an invalid activity page", invalidSource)
	}

	ids := lo.Map(*response.JSON200, func(activity sdk.SummaryActivity, _ int) int64 { return lo.FromPtr(activity.Id) })
	if lo.SomeBy(ids, func(id int64) bool { return id <= 0 }) {
		return nil, terminal("Strava returned an invalid activity identity", invalidSource)
	}

	return lo.Uniq(ids), nil
}
