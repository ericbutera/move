// Package recording decodes originals supplied by strava-integration.
package recording

import (
	"io"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/core/temporal"
)

// Decode is the Strava JSON adapter seam used by the shared sample-creation stage.
func Decode(io.Reader, activity.Import) (activity.Recording, error) {
	// TODO: implement the strava-integration JSON contract.
	return activity.Recording{}, temporal.Unimplemented()
}
