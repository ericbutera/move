package strava

import (
	"time"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/google/uuid"
)

func (scope Scope) Validate() error {
	if scope.OwnerID == uuid.Nil || scope.ConnectionID == uuid.Nil || scope.CommandID == uuid.Nil {
		return terminal("Owner, connection and command identities are required", invalidInput)
	}

	return nil
}

func validateCapture(input CaptureInput) error {
	if err := input.Validate(); err != nil {
		return err
	}

	if input.ActivityID <= 0 {
		return terminal("A positive Strava activity ID is required", invalidInput)
	}

	return nil
}

func validateCredentials(scope Scope, credentials Credentials, now time.Time) error {
	if credentials.OwnerID != scope.OwnerID || credentials.ConnectionID != scope.ConnectionID {
		return terminal("Strava connection does not match the requested owner", invalidSource)
	}

	if credentials.AccessToken == "" || credentials.AthleteID <= 0 || !credentials.ExpiresAt.After(now) {
		return terminal("A valid stored Strava connection is required", rejected)
	}

	return nil
}

func importInput(input CaptureInput, source SourceReference) (activityimport.Input, error) {
	if source.OwnerID != input.OwnerID || source.ConnectionID != input.ConnectionID ||
		source.ProviderActivityID != input.ActivityID || source.SourceID == uuid.Nil ||
		source.Revision == "" || len(source.Revision) > 128 {
		return activityimport.Input{}, terminal("Retained source does not match its requested identity", invalidSource)
	}

	return activityimport.Input{OwnerID: source.OwnerID, SourceID: source.SourceID, Revision: source.Revision}, nil
}

func (input SyncInput) Validate() error {
	if err := input.Scope.Validate(); err != nil {
		return err
	}

	if input.After < 0 || input.Before <= input.After || input.PageSize < 1 || input.PageSize > MaxPageSize ||
		input.NextPage < 1 || input.PagesPerRun < 1 || input.PagesPerRun > DefaultPagesPerRun {
		return terminal("Strava sync requires a bounded page/window", invalidInput)
	}

	return nil
}
