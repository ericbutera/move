package activitycsv

import (
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
)

const (
	Provenance = "strava/archive"
	dateLayout = "Jan 2, 2006, 3:04:05 PM"
)

// Summary accepts the inspected UTC export date and native SI totals only.
func (row Row) Summary() (activity.Summary, error) {
	result := activity.Summary{Title: row.Metadata.Title}
	if row.Filename != "" || row.Metadata.ActivityID == "" || row.Metadata.SportType == "" {
		return result, recording.Invalid("not a summary-only Strava activity")
	}

	started, err := time.Parse(dateLayout, row.text("Activity Date"))
	if err != nil {
		return result, recording.Invalid("invalid Strava CSV activity date")
	}

	result.StartedAt = &started
	if err := row.metrics(&result.Metrics); err != nil {
		return result, err
	}
	// Derive an end only from declared elapsed, never moving or timer time.
	if elapsed := row.metricText("Elapsed Time"); elapsed != "" {
		duration, err := time.ParseDuration(elapsed + "s")
		if err != nil {
			return result, recording.Invalid("invalid Strava CSV elapsed duration")
		}

		result.EndedAt = new(started.Add(duration))
	}

	return result, nil
}

func (row Row) metrics(metrics *activity.Metrics) error {
	metrics.Provenance = map[string]string{}

	fields := []struct {
		column, name string
		target       **float64
	}{
		{"Calories", "energy", &metrics.Energy},
		{"Elapsed Time", "elapsed", &metrics.Elapsed},
		{"Moving Time", "moving", &metrics.Moving},
		{"Timer Time", "timer", &metrics.Timer},
		{"Distance", "distance", &metrics.Distance},
		{"Elevation Gain", "ascent", &metrics.Ascent},
		{"Elevation Loss", "descent", &metrics.Descent},
		{"Average Speed", "average_speed", &metrics.AverageSpeed},
		{"Max Speed", "max_speed", &metrics.MaxSpeed},
		{"Average Heart Rate", "average_heart_rate", &metrics.AverageHeartRate},
		{"Max Heart Rate", "max_heart_rate", &metrics.MaxHeartRate},
		{"Average Cadence", "average_cadence", &metrics.AverageCadence},
		{"Max Cadence", "max_cadence", &metrics.MaxCadence},
		{"Average Watts", "average_power", &metrics.AveragePower},
		{"Max Watts", "max_power", &metrics.MaxPower},
	}
	for _, field := range fields {
		value := row.number(field.column)
		if row.metricText(field.column) != "" && value == nil {
			return recording.Invalid("invalid Strava CSV " + field.column)
		}

		if field.column == "Calories" {
			value = recording.KilocaloriesToJoules(value)
		}

		recording.SetMetric(field.target, value, field.name, Provenance, metrics)
	}

	return nil
}
