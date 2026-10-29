package strava

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	sdk "github.com/ericbutera/move/sdk/strava"
	"github.com/samber/lo"
	"go.temporal.io/sdk/temporal"
)

type Activities struct {
	api      MoveAPI
	provider *sdk.ClientWithResponses
	now      func() time.Time
}

func NewActivities(api MoveAPI, provider *sdk.ClientWithResponses, now func() time.Time) *Activities {
	return &Activities{api: api, provider: provider, now: now}
}

func (activities *Activities) Capture(ctx context.Context, input CaptureInput) (SourceReference, error) {
	if err := validateCapture(input); err != nil {
		return SourceReference{}, err
	}

	cached, err := activities.api.FindCapture(ctx, input)
	if err != nil {
		return SourceReference{}, err
	}

	if source, found := cached.Get(); found {
		return checkedSource(input, source)
	}

	credentials, err := activities.connection(ctx, input.Scope)
	if err != nil {
		return SourceReference{}, err
	}

	body, err := activities.fetch(ctx, input, credentials)
	if err != nil {
		return SourceReference{}, err
	}

	source, err := activities.api.SaveCapture(ctx, input, body)
	if err != nil {
		return SourceReference{}, err
	}

	return checkedSource(input, source)
}

func (activities *Activities) connection(ctx context.Context, scope Scope) (Credentials, error) {
	credentials, err := activities.api.Connection(ctx, scope)
	if err != nil {
		return Credentials{}, err
	}

	return credentials, validateCredentials(scope, credentials, activities.now())
}

func (activities *Activities) fetch(
	ctx context.Context, input CaptureInput, credentials Credentials,
) (CaptureBody, error) {
	response, err := activities.provider.GetActivityByIdWithResponse(ctx, input.ActivityID,
		&sdk.GetActivityByIdParams{IncludeAllEfforts: new(true)}, bearer(credentials.AccessToken))
	if err != nil {
		return CaptureBody{}, providerTransportError(err)
	}

	if response.StatusCode() != http.StatusOK {
		return CaptureBody{}, providerError(response.StatusCode(), response.HTTPResponse.Header, activities.now())
	}

	if response.JSON200 == nil || response.JSON200.Id == nil || *response.JSON200.Id != input.ActivityID ||
		response.JSON200.Athlete == nil || response.JSON200.Athlete.Id == nil ||
		*response.JSON200.Athlete.Id != credentials.AthleteID {
		return CaptureBody{}, terminal("Strava detail does not match its requested activity and athlete", invalidSource)
	}

	body := CaptureBody{
		ActivityBody: response.Body, StreamsStatus: Manual,
	}
	if lo.FromPtr(response.JSON200.Manual) {
		return body, nil
	}

	streams, status, err := activities.streams(ctx, input.ActivityID, credentials.AccessToken)
	body.StreamsBody, body.StreamsStatus = streams, status

	return body, err
}

func checkedSource(input CaptureInput, source SourceReference) (SourceReference, error) {
	_, err := importInput(input, source)

	return source, err
}

func bearer(token string) sdk.RequestEditorFn {
	return func(_ context.Context, request *http.Request) error {
		const (
			authorizationHeader = "Authorization"
			bearerPrefix        = "Bearer "
		)
		request.Header.Set(authorizationHeader, bearerPrefix+token)

		return nil
	}
}

func providerTransportError(err error) error {
	if errors.Is(err, context.Canceled) {
		return err
	}

	var (
		sizeFailure   *http.MaxBytesError
		syntaxFailure *json.SyntaxError
		typeFailure   *json.UnmarshalTypeError
	)
	if errors.As(err, &sizeFailure) || errors.As(err, &syntaxFailure) || errors.As(err, &typeFailure) {
		return terminal("Strava response exceeds its size limit or is invalid JSON", invalidSource)
	}

	return temporal.NewApplicationError("Strava response unavailable", unavailable)
}
