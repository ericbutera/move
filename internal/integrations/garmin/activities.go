// Package garmin owns Garmin-specific activity ingestion.
package garmin

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/core/temporal"
)

// ExtractActivities will read a Garmin account-export ZIP and return saved activity references.
func ExtractActivities(context.Context, activity.Import) ([]activity.Import, error) {
	// TODO: implement
	return nil, temporal.Unimplemented()
}
