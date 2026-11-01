// Package ingestion runs the shared ActivityImport workflow and its Temporal Activities.
// Manual uploads, extracted bulk activities and Strava imports all call this shared DAG.
package ingestion

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/core/temporal"
)

// LoadFIT is the shared ActivityImport load step for FIT data.
// It will read the RawActivity URI and return the Activity URI for SaveActivity.
func LoadFIT(context.Context, activity.Import) (string, error) {
	// TODO: implement
	return "", temporal.Unimplemented()
}

// LoadGPX is the shared ActivityImport load step for GPX data.
// It will read the RawActivity URI and return the Activity URI for SaveActivity.
func LoadGPX(context.Context, activity.Import) (string, error) {
	// TODO: implement
	return "", temporal.Unimplemented()
}

// LoadTCX is the shared ActivityImport load step for TCX data.
// It will read the RawActivity URI and return the Activity URI for SaveActivity.
func LoadTCX(context.Context, activity.Import) (string, error) {
	// TODO: implement
	return "", temporal.Unimplemented()
}

// SaveActivity is the shared ActivityImport save step after the format-specific load.
// It will persist storage_uri, user, SHA-256 and original filename from Import, plus
// the recorded title (or filename fallback), start_at and geographic location.
func SaveActivity(context.Context, activity.Import, string) error {
	// TODO: implement
	return temporal.Unimplemented()
}
