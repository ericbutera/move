package fitness

import (
	"math"

	"github.com/ericbutera/move/internal/activity"
)

func zoneIntensity(zones []activity.HeartRateZone) (float64, bool) {
	// Bike coefficients estimate intensity; they are not measured power.
	intensities := [...]float64{0.55, 0.65, 0.75, 0.85, 0.95}

	var (
		total, weighted float64
		seen            [5]bool
	)
	for _, zone := range zones {
		if zone.Zone < 1 || zone.Zone > len(intensities) || seen[zone.Zone-1] || zone.DurationSeconds < 0 || math.IsNaN(zone.DurationSeconds) || math.IsInf(zone.DurationSeconds, 0) {
			return 0, false
		}

		seen[zone.Zone-1] = true
		total += zone.DurationSeconds
		weighted += zone.DurationSeconds * intensities[zone.Zone-1]
	}

	if total <= 0 || math.IsInf(total, 0) {
		return 0, false
	}

	return weighted / total, true
}
