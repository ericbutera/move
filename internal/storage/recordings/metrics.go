package recordings

import "github.com/ericbutera/move/internal/activity"

type metricField struct {
	name   string
	column string
	value  **float64
}

func metricFields(metrics *activity.Metrics) []metricField {
	return []metricField{
		{name: "distance", column: "distance_m", value: &metrics.Distance},
		{name: "elapsed", column: "elapsed_seconds", value: &metrics.Elapsed},
		{name: "timer", column: "timer_seconds", value: &metrics.Timer},
		{name: "moving", column: "moving_seconds", value: &metrics.Moving},
		{name: "ascent", column: "ascent_m", value: &metrics.Ascent},
		{name: "descent", column: "descent_m", value: &metrics.Descent},
		{name: "average_speed", column: "average_speed_mps", value: &metrics.AverageSpeed},
		{name: "average_heart_rate", column: "average_heart_rate_bpm", value: &metrics.AverageHeartRate},
		{name: "max_heart_rate", column: "max_heart_rate_bpm", value: &metrics.MaxHeartRate},
		{name: "energy", column: "energy_j", value: &metrics.Energy},
		{name: "max_speed", column: "max_speed_mps", value: &metrics.MaxSpeed},
		{name: "average_cadence", column: "average_cadence_rpm", value: &metrics.AverageCadence},
		{name: "max_cadence", column: "max_cadence_rpm", value: &metrics.MaxCadence},
		{name: "average_power", column: "average_power_w", value: &metrics.AveragePower},
		{name: "max_power", column: "max_power_w", value: &metrics.MaxPower},
	}
}

func metricColumns() []string {
	fields := metricFields(&activity.Metrics{})

	columns := make([]string, 0, 2*len(fields))
	for _, field := range fields {
		columns = append(columns, field.column, field.name+"_source")
	}

	return columns
}

func metricValues(metrics activity.Metrics) []any {
	fields := metricFields(&metrics)

	values := make([]any, 0, 2*len(fields))
	for _, field := range fields {
		values = append(values, *field.value, provenance(metrics, field.name))
	}

	return values
}

type rowScanner interface{ Scan(...any) error }

// scanMetrics shares the exact column ordering used by lap and session writes.
func scanMetrics(row rowScanner, metrics *activity.Metrics, leading ...any) error {
	fields := metricFields(metrics)
	sources := make([]*string, len(fields))

	targets := leading
	for index, field := range fields {
		targets = append(targets, field.value, &sources[index])
	}

	if err := row.Scan(targets...); err != nil {
		return err
	}

	metrics.Provenance = map[string]string{}

	for index, field := range fields {
		if sources[index] != nil {
			metrics.Provenance[field.name] = *sources[index]
		}
	}

	return nil
}
