package recording

import (
	"bytes"
	"encoding/json"
	"slices"

	"github.com/ericbutera/move/internal/activity"
	common "github.com/ericbutera/move/internal/recording"
)

type appTable struct {
	Fields []string            `json:"fields"`
	Values [][]json.RawMessage `json:"values"`
}

func decodeAppTables(data json.RawMessage, value *activity.Recording) error {
	var tables []appTable

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&tables); err != nil || len(tables) == 0 || len(tables) > 2 {
		return common.Invalid("unsupported Strava app data tables")
	}

	seen := map[bool]bool{}

	for _, table := range tables {
		events := slices.Contains(table.Fields, "pause_type")
		if seen[events] {
			return common.Invalid("duplicate Strava app data table")
		}

		seen[events] = true
		if err := table.validate(events); err != nil {
			return err
		}

		if err := table.appendRows(value, events); err != nil {
			return err
		}
	}

	if !seen[false] {
		return common.Invalid("missing Strava app observation table")
	}

	return nil
}

func (table appTable) validate(events bool) error {
	if !slices.Contains(table.Fields, "time") || len(table.Values) > common.MaxSamples {
		return common.Invalid("invalid Strava app table size or time field")
	}

	supported := []string{
		"time", "latlng", "elevation", "h_accuracy", "v_accuracy", "speed", "course", "device_time", "distance",
	}
	if events {
		supported = []string{"time", "pause_type"}
	}

	seen := map[string]bool{}
	for _, field := range table.Fields {
		if seen[field] || !slices.Contains(supported, field) {
			return common.Invalid("unsupported or duplicate Strava app field")
		}

		seen[field] = true
	}

	for _, row := range table.Values {
		if len(row) != len(table.Fields) {
			return common.Invalid("unaligned Strava app row")
		}
	}

	return nil
}

func (table appTable) appendRows(value *activity.Recording, events bool) error {
	for _, values := range table.Values {
		row := make(appRow, len(table.Fields))
		for index, field := range table.Fields {
			row[field] = values[index]
		}

		if events {
			event, err := row.event()
			if err != nil {
				return err
			}

			value.Events = append(value.Events, event)
		} else {
			sample, err := row.sample()
			if err != nil {
				return err
			}

			value.Samples = append(value.Samples, sample)
		}
	}

	return nil
}
