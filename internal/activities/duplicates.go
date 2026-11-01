package activities

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/ericbutera/move/internal/activitytypes"
)

const (
	ActivityOverlapWindow  = 2 * time.Minute
	minimumOverlapFraction = 0.9
)

// DuplicateReason treats substantially overlapping partial activities as candidates.
func DuplicateReason(incoming, existing ParsedActivity) string {
	knownTypes := incoming.Type != activitytypes.Unknown && existing.Type != activitytypes.Unknown
	if knownTypes && family(incoming.Type) != family(existing.Type) {
		return ""
	}

	startDifference := incoming.Start.Sub(existing.Start).Abs()

	endDifference := incoming.End.Sub(existing.End).Abs()
	if startDifference <= ActivityOverlapWindow && endDifference <= ActivityOverlapWindow {
		return fmt.Sprintf(
			"Start and end times are within %.0f minutes of an existing activity.", ActivityOverlapWindow.Minutes(),
		)
	}

	overlap := min(incoming.End.Unix(), existing.End.Unix()) - max(incoming.Start.Unix(), existing.Start.Unix())

	shorter := min(incoming.End.Sub(incoming.Start), existing.End.Sub(existing.Start)).Seconds()
	if shorter > 0 && float64(overlap)/shorter >= minimumOverlapFraction {
		return fmt.Sprintf(
			"Activity overlaps at least %.0f%% of the shorter activity (%d minutes).",
			minimumOverlapFraction*100, int(math.Round(shorter/time.Minute.Seconds())),
		)
	}

	return ""
}

func family(kind activitytypes.Type) string {
	if strings.Contains(string(kind), "bike") || kind == activitytypes.Cyclocross {
		return "bike"
	}

	if kind == activitytypes.Run || kind == activitytypes.TrailRun || kind == activitytypes.VirtualRun {
		return "run"
	}

	return string(kind)
}
