package activitycsv

import (
	"strconv"
	"strings"

	"github.com/ericbutera/move/internal/recording"
)

type columns struct{ fields, metrics map[string]int }

func parseColumns(header []string) (columns, error) {
	result := columns{fields: map[string]int{}, metrics: map[string]int{}}

	for index, name := range header {
		switch name {
		case "Activity ID", "Activity Date", "Activity Name", "Activity Type", "Filename":
			if _, duplicate := result.fields[name]; duplicate {
				return result, recording.Invalid("ambiguous Strava CSV column")
			}

			result.fields[name] = index
		}
	}

	for _, name := range []string{"Activity ID", "Activity Name", "Activity Type", "Filename"} {
		if _, found := result.fields[name]; !found {
			return result, recording.Invalid("not a Strava account activity CSV")
		}
	}
	// Duplicate display columns precede Filename. Only the later block has SI units.
	for index := result.fields["Filename"] + 1; index < len(header); index++ {
		name := header[index]
		if _, duplicate := result.metrics[name]; duplicate {
			return result, recording.Invalid("ambiguous Strava CSV metric")
		}

		result.metrics[name] = index
	}

	return result, nil
}

func (row Row) metricText(name string) string {
	index, found := row.columns.metrics[name]
	if !found {
		return ""
	}

	return strings.TrimSpace(row.fields[index])
}

func (row Row) number(name string) *float64 {
	value, err := strconv.ParseFloat(row.metricText(name), 64)
	if err != nil {
		return nil
	}

	return recording.Nonnegative(&value)
}
