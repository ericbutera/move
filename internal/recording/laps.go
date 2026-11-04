package recording

import "github.com/ericbutera/move/internal/activity"

// summarizeLaps derives TCX totals from the retained laps in the shared summary stage.
func summarizeLaps(value *activity.Recording) {
	if value.TypeFields.Vocabulary != activity.FormatTCX || len(value.Laps) == 0 {
		return
	}

	metrics := &value.Summary.Metrics
	for _, field := range []struct {
		name      string
		target    **float64
		read      func(activity.Metrics) *float64
		aggregate func([]activity.Lap, func(activity.Metrics) *float64) *float64
		origin    string
	}{
		{
			"distance", &metrics.Distance, func(m activity.Metrics) *float64 { return m.Distance },
			sumLapMetrics, "recorded-laps",
		},
		{"timer", &metrics.Timer, func(m activity.Metrics) *float64 { return m.Timer }, sumLapMetrics, "recorded-laps"},
		{"energy", &metrics.Energy, func(m activity.Metrics) *float64 { return m.Energy }, sumLapMetrics, "recorded-laps"},
		{
			"average_speed", &metrics.AverageSpeed, func(m activity.Metrics) *float64 { return m.AverageSpeed },
			timerWeightedLapAverage, "lap-timer-weighted",
		},
		{
			"average_heart_rate", &metrics.AverageHeartRate, func(m activity.Metrics) *float64 { return m.AverageHeartRate },
			timerWeightedLapAverage, "lap-timer-weighted",
		},
		{
			"average_cadence", &metrics.AverageCadence, func(m activity.Metrics) *float64 { return m.AverageCadence },
			timerWeightedLapAverage, "lap-timer-weighted",
		},
		{
			"average_power", &metrics.AveragePower, func(m activity.Metrics) *float64 { return m.AveragePower },
			timerWeightedLapAverage, "lap-timer-weighted",
		},
		{"max_speed", &metrics.MaxSpeed, func(m activity.Metrics) *float64 { return m.MaxSpeed }, maxLapMetrics, "lap-max"},
		{
			"max_heart_rate", &metrics.MaxHeartRate, func(m activity.Metrics) *float64 { return m.MaxHeartRate },
			maxLapMetrics, "lap-max",
		},
		{
			"max_cadence", &metrics.MaxCadence, func(m activity.Metrics) *float64 { return m.MaxCadence },
			maxLapMetrics, "lap-max",
		},
		{"max_power", &metrics.MaxPower, func(m activity.Metrics) *float64 { return m.MaxPower }, maxLapMetrics, "lap-max"},
	} {
		SetMetric(field.target, field.aggregate(value.Laps, field.read), field.name, field.origin, metrics)
	}
}

func sumLapMetrics(laps []activity.Lap, read func(activity.Metrics) *float64) *float64 {
	total := 0.0

	for _, lap := range laps {
		value := Nonnegative(read(lap.Metrics))
		if value == nil {
			return nil
		}

		total += *value
	}

	return Nonnegative(&total)
}

func maxLapMetrics(laps []activity.Lap, read func(activity.Metrics) *float64) *float64 {
	maximum := 0.0

	for _, lap := range laps {
		value := Nonnegative(read(lap.Metrics))
		if value == nil {
			return nil
		}

		maximum = max(maximum, *value)
	}

	return &maximum
}

func timerWeightedLapAverage(laps []activity.Lap, read func(activity.Metrics) *float64) *float64 {
	var weighted, duration float64

	for _, lap := range laps {
		timer := Nonnegative(lap.Metrics.Timer)
		if timer == nil {
			return nil
		}

		if *timer == 0 {
			continue
		}

		value := Nonnegative(read(lap.Metrics))
		if value == nil {
			return nil
		}

		weighted += *value * *timer
		duration += *timer
	}

	if duration <= 0 {
		return nil
	}

	return Nonnegative(new(weighted / duration))
}
