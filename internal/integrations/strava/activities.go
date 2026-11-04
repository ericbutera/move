// Package strava owns ingestion from the strava-integration service and Strava account exports.
package strava

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
)

// FetchRawActivity will fetch JSON from strava-integration and save it before shared import.
func FetchRawActivity(context.Context, activity.Import, int64) (activity.Import, error) {
	// TODO: implement
	return activity.Import{},
		temporal.NewNonRetryableApplicationError("legacy acquisition is unavailable",
			"unimplemented",
			nil)
}

// AccountOperation is the unimplemented connect/disconnect/upsert activity.
func AccountOperation(context.Context, uuid.UUID) error {
	// TODO: implement
	return temporal.NewNonRetryableApplicationError("legacy account operation is unavailable", "unimplemented", nil)
}
