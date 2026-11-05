package fit

import "github.com/ericbutera/move/internal/activity"

const fractionalCadenceScale = 128

func speed(enhanced uint32, legacy uint16) *float64 {
	if value := uint32Value(enhanced, 1000); value != nil {
		return value
	}

	return uint16Value(legacy, 1000)
}

func cadence(whole, fraction uint8) *float64 {
	value := uint8Value(whole)
	if value == nil {
		return nil
	}

	if part := uint8Value(fraction); part != nil {
		*value += *part / fractionalCadenceScale
	}

	return value
}

func recordMetrics(metrics *activity.Metrics, origin string) {
	metrics.Provenance = map[string]string{}
	for name, value := range map[string]*float64{
		"distance": metrics.Distance, "elapsed": metrics.Elapsed, "timer": metrics.Timer,
		"moving": metrics.Moving, "ascent": metrics.Ascent, "descent": metrics.Descent, "energy": metrics.Energy,
		"average_speed": metrics.AverageSpeed, "max_speed": metrics.MaxSpeed,
		"average_heart_rate": metrics.AverageHeartRate, "max_heart_rate": metrics.MaxHeartRate,
		"average_cadence": metrics.AverageCadence, "max_cadence": metrics.MaxCadence,
		"average_power": metrics.AveragePower, "max_power": metrics.MaxPower,
	} {
		if value != nil {
			metrics.Provenance[name] = origin
		}
	}
}
