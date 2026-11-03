package recording

import (
	"math"

	"github.com/ericbutera/move/internal/activity"
)

// SummarizeSignals fills missing display summaries, preserving native declarations.
func SummarizeSignals(value *activity.Recording) {
	metrics := &value.Summary.Metrics
	if metrics.Provenance == nil {
		metrics.Provenance = map[string]string{}
	}

	if metrics.Distance != nil && metrics.Elapsed != nil && *metrics.Elapsed > 0 {
		speed := *metrics.Distance / *metrics.Elapsed
		SetMetric(&metrics.AverageSpeed, Nonnegative(&speed), "average_speed", "distance-elapsed-v1", metrics)
	}

	for _, sensor := range []struct {
		name             string
		average, maximum **float64
		read             func(activity.Sample) *float64
	}{
		{"speed", &metrics.AverageSpeed, &metrics.MaxSpeed, func(sample activity.Sample) *float64 { return sample.Speed }},
		{
			"heart_rate",
			&metrics.AverageHeartRate,
			&metrics.MaxHeartRate,
			func(sample activity.Sample) *float64 { return sample.HeartRate },
		},

		{
			"cadence",
			&metrics.AverageCadence,
			&metrics.MaxCadence,
			func(sample activity.Sample) *float64 { return sample.Cadence },
		},

		{"power", &metrics.AveragePower, &metrics.MaxPower, func(sample activity.Sample) *float64 { return sample.Power }},
	} {
		read := sensor.read
		source := "sample-max-v1"

		if sensor.name == "speed" && value.ContinuityVersion >= 2 {
			read = func(sample activity.Sample) *float64 { return supportedSpeed(sample.Speed) }
			source = "sample-max-plausible-speed-v1"
		}

		average, maximum := sampleStatistics(value.Samples, read)
		// Speed is a distance/time summary; do not average instantaneous readings.
		if sensor.name != "speed" {
			SetMetric(sensor.average, average, "average_"+sensor.name, "sample-mean-v1", metrics)
		}

		SetMetric(sensor.maximum, maximum, "max_"+sensor.name, source, metrics)
	}
}

func sampleStatistics(samples []activity.Sample, read func(activity.Sample) *float64) (*float64, *float64) {
	var sum, maximum float64

	count := 0

	for _, sample := range samples {
		value := Nonnegative(read(sample))
		if value == nil {
			continue
		}

		sum += *value
		maximum = math.Max(maximum, *value)
		count++
	}

	if count == 0 {
		return nil, nil
	}

	return new(sum / float64(count)), &maximum
}
