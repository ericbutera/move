package strava

import "github.com/google/uuid"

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
