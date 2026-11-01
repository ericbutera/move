package activities

import (
	"context"

	"github.com/ericbutera/move/contracts/activityimport"
	strava "github.com/ericbutera/move/internal/integrations/strava/workflows"
	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
)

// Planned integrations fail explicitly rather than reporting unimplemented work as imported.
func extractArchive(context.Context, activityimport.Input) ([]activityimport.Input, error) {
	return nil, notImplemented()
}

func fetchStrava(context.Context, strava.ActivityInput) (activityimport.Input, error) {
	return activityimport.Input{}, notImplemented()
}

func stravaAccount(context.Context, uuid.UUID) error {
	return notImplemented()
}

func notImplemented() error {
	return temporal.NewNonRetryableApplicationError("this intake is not implemented yet", "not-implemented", nil)
}
