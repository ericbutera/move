package tcx

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
)

func (result *builder) append(source lap) error {
	start, err := recording.ParseTime(source.Start, &result.Summary)
	if err != nil {
		return err
	}

	lap := activity.Lap{
		StartedAt: recording.TimePointer(start), FirstSample: len(result.Samples), Metrics: lapMetrics(source),
	}
	for _, track := range source.Tracks {
		if err := result.appendTrack(track); err != nil {
			return err
		}
	}

	earliest, latest := recording.SampleTimeBounds(result.Samples[lap.FirstSample:])
	if lap.StartedAt == nil {
		lap.StartedAt = earliest
	}

	lap.EndedAt = latest
	if lap.StartedAt != nil && lap.EndedAt != nil && !lap.EndedAt.Before(*lap.StartedAt) {
		lap.Metrics.Elapsed = new(lap.EndedAt.Sub(*lap.StartedAt).Seconds())
		lap.Metrics.Provenance["elapsed"] = "recorded-lap-bounds"
	}

	fillLapSpeed(&lap.Metrics)
	lap.SampleCount = len(result.Samples) - lap.FirstSample
	result.Laps = append(result.Laps, lap)

	return nil
}

func lapMetrics(source lap) activity.Metrics {
	extension := source.Extensions.LX

	cadence, maximumCadence := source.Cadence, extension.MaxBikeCadence
	if cadence == nil {
		cadence = extension.AverageRunCadence
	}

	if maximumCadence == nil {
		maximumCadence = extension.MaxRunCadence
	}

	metrics := activity.Metrics{Provenance: map[string]string{}}
	for _, field := range []struct {
		target **float64
		value  *float64
		name   string
	}{
		{&metrics.Distance, source.Distance, "distance"},
		{&metrics.Timer, source.Timer, "timer"},
		{&metrics.Energy, kilocaloriesToJoules(source.Calories), "energy"},
		{&metrics.AverageSpeed, extension.AverageSpeed, "average_speed"},
		{&metrics.MaxSpeed, source.MaxSpeed, "max_speed"},
		{&metrics.AverageHeartRate, source.AverageHeartRate, "average_heart_rate"},
		{&metrics.MaxHeartRate, source.MaxHeartRate, "max_heart_rate"},
		{&metrics.AverageCadence, cadence, "average_cadence"},
		{&metrics.MaxCadence, maximumCadence, "max_cadence"},
		{&metrics.AveragePower, extension.AveragePower, "average_power"},
		{&metrics.MaxPower, extension.MaxPower, "max_power"},
	} {
		recording.SetMetric(field.target, recording.Nonnegative(field.value), field.name, "recorded-lap", &metrics)
	}

	return metrics
}

func kilocaloriesToJoules(value *float64) *float64 {
	if value = recording.Nonnegative(value); value == nil {
		return nil
	}

	return recording.Nonnegative(new(*value * 4184))
}

func fillLapSpeed(metrics *activity.Metrics) {
	duration, origin := metrics.Timer, "lap-distance-timer"
	if duration == nil {
		duration, origin = metrics.Elapsed, "lap-distance-elapsed"
	}

	if metrics.Distance != nil && duration != nil && *duration > 0 {
		speed := recording.Nonnegative(new(*metrics.Distance / *duration))
		recording.SetMetric(&metrics.AverageSpeed, speed, "average_speed", origin, metrics)
	}
}
