package recording

import "github.com/ericbutera/move/internal/activity"

// summarizeLaps derives TCX totals from the retained laps in the shared summary stage.
func summarizeLaps(value *activity.Recording) {
	if value.TypeFields.Vocabulary != activity.FormatTCX || len(value.Laps) == 0 {
		return
	}

	rows := make([]activity.Metrics, 0, len(value.Laps))
	for _, lap := range value.Laps {
		rows = append(rows, lap.Metrics)
	}

	aggregateMetrics(&value.Summary.Metrics, rows, "recorded-laps", "lap-timer-weighted", "lap-max")
}

func aggregateMetrics(metrics *activity.Metrics, rows []activity.Metrics,
	totalSource, averageSource, maxSource string,
) {
	for _, field := range []struct {
		name      string
		target    **float64
		read      func(activity.Metrics) *float64
		aggregate func([]activity.Metrics, func(activity.Metrics) *float64) *float64
		origin    string
	}{
		{
			"distance", &metrics.Distance, func(m activity.Metrics) *float64 { return m.Distance },
			sumMetrics, totalSource,
		},
		{"timer", &metrics.Timer, func(m activity.Metrics) *float64 { return m.Timer }, sumMetrics, totalSource},
		{"energy", &metrics.Energy, func(m activity.Metrics) *float64 { return m.Energy }, sumMetrics, totalSource},
		{
			"average_speed", &metrics.AverageSpeed, func(m activity.Metrics) *float64 { return m.AverageSpeed },
			timerWeightedAverage, averageSource,
		},
		{
			"average_heart_rate", &metrics.AverageHeartRate, func(m activity.Metrics) *float64 { return m.AverageHeartRate },
			timerWeightedAverage, averageSource,
		},
		{
			"average_cadence", &metrics.AverageCadence, func(m activity.Metrics) *float64 { return m.AverageCadence },
			timerWeightedAverage, averageSource,
		},
		{
			"average_power", &metrics.AveragePower, func(m activity.Metrics) *float64 { return m.AveragePower },
			timerWeightedAverage, averageSource,
		},
		{"max_speed", &metrics.MaxSpeed, func(m activity.Metrics) *float64 { return m.MaxSpeed }, maxMetrics, maxSource},
		{
			"max_heart_rate", &metrics.MaxHeartRate, func(m activity.Metrics) *float64 { return m.MaxHeartRate },
			maxMetrics, maxSource,
		},
		{
			"max_cadence", &metrics.MaxCadence, func(m activity.Metrics) *float64 { return m.MaxCadence },
			maxMetrics, maxSource,
		},
		{"max_power", &metrics.MaxPower, func(m activity.Metrics) *float64 { return m.MaxPower }, maxMetrics, maxSource},
	} {
		SetMetric(field.target, field.aggregate(rows, field.read), field.name, field.origin, metrics)
	}
}

func sumMetrics(rows []activity.Metrics, read func(activity.Metrics) *float64) *float64 {
	total := 0.0

	for _, row := range rows {
		value := Nonnegative(read(row))
		if value == nil {
			return nil
		}

		total += *value
	}

	return Nonnegative(&total)
}

func maxMetrics(rows []activity.Metrics, read func(activity.Metrics) *float64) *float64 {
	maximum := 0.0

	for _, row := range rows {
		value := Nonnegative(read(row))
		if value == nil {
			return nil
		}

		maximum = max(maximum, *value)
	}

	return &maximum
}

func timerWeightedAverage(rows []activity.Metrics, read func(activity.Metrics) *float64) *float64 {
	var weighted, duration float64

	for _, row := range rows {
		timer := Nonnegative(row.Timer)
		if timer == nil {
			return nil
		}

		if *timer == 0 {
			continue
		}

		value := Nonnegative(read(row))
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
