package fitness

import (
	"math"

	"github.com/ericbutera/move/internal/activity"
)

// Bike's five configured-zone intensity coefficients are estimates, not measured power.
var zoneIntensities = [...]float64{0.55, 0.65, 0.75, 0.85, 0.95}

func zoneIntensity(zones []activity.HeartRateZone) (float64, bool) {
	var total, weighted float64
	var seen [5]bool
	for _, zone := range zones {
		if zone.Zone < 1 || zone.Zone > len(zoneIntensities) || seen[zone.Zone-1] || zone.DurationSeconds < 0 || math.IsNaN(zone.DurationSeconds) || math.IsInf(zone.DurationSeconds, 0) {
			return 0, false
		}
		seen[zone.Zone-1] = true
		total += zone.DurationSeconds
		weighted += zone.DurationSeconds * zoneIntensities[zone.Zone-1]
	}
	if total <= 0 || math.IsInf(total, 0) {
		return 0, false
	}
	return weighted / total, true
}
