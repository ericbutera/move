// Package strava owns ingestion from the strava-integration service and Strava account exports.
package strava

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/core/temporal"
	"github.com/google/uuid"
)

// ExtractActivities will read a Strava account-export ZIP and return saved activity references.
func ExtractActivities(context.Context, activity.Import) ([]activity.Import, error) {
	// TODO: implement
	return nil, temporal.Unimplemented()
}

// FetchRawActivity will fetch JSON from strava-integration and save it before shared import.
func FetchRawActivity(context.Context, activity.Import, int64) (activity.Import, error) {
	// TODO: implement
	return activity.Import{}, temporal.Unimplemented()
}

// AccountOperation is the unimplemented connect/disconnect/upsert activity.
func AccountOperation(context.Context, uuid.UUID) error {
	// TODO: implement
	return temporal.Unimplemented()
}

// LoadJSON is the Strava JSON load step called by the shared ActivityImport DAG.
// It will read the saved JSON and return the Activity URI for the shared save step.
func LoadJSON(context.Context, activity.Import) (string, error) {
	// TODO: implement
	return "", temporal.Unimplemented()
}
