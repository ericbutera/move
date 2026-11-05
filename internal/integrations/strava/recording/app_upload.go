package recording

import (
	"encoding/json"
	"strings"

	"github.com/ericbutera/move/internal/activity"
	common "github.com/ericbutera/move/internal/recording"
)

const appUploadProvenance = "strava/app-upload"

type appMetadata struct {
	DataType     string   `json:"data_type"`
	TimeField    string   `json:"time_series_field"`
	ActivityType string   `json:"activity_type"`
	Name         string   `json:"activity_name"`
	StartDate    string   `json:"start_date"`
	Timer        *float64 `json:"timer_time"`
	Elapsed      *float64 `json:"elapsed_time"`
	Distance     *float64 `json:"override_distance"`
}

func decodeAppUpload(input envelope, source activity.Import) (activity.Recording, error) {
	var metadata appMetadata
	if err := json.Unmarshal(input.Metadata, &metadata); err != nil || metadata.DataType != "json" ||
		metadata.TimeField != "time" || strings.TrimSpace(metadata.ActivityType) == "" {
		return activity.Recording{}, common.Invalid("unsupported Strava app metadata")
	}

	value := common.New(source)
	if err := metadata.apply(&value); err != nil {
		return activity.Recording{}, err
	}

	if err := decodeAppTables(input.Data, &value); err != nil {
		return activity.Recording{}, err
	}

	// Every native pause marker fences continuity, without guessing moving time or
	// translating an undocumented pause enum into FIT timer events.
	markAppBreaks(value.Samples, value.Events)

	if err := common.Prepare(&value); err != nil {
		return activity.Recording{}, err
	}

	return value, nil
}

func (input appMetadata) apply(value *activity.Recording) error {
	start, err := common.ParseTime(input.StartDate, &value.Summary)
	if err != nil || start.IsZero() {
		return common.Invalid("invalid Strava app start time")
	}

	value.Summary.StartedAt = new(start)
	value.Summary.Title = input.Name
	value.SetType(activity.TypeFields{
		Vocabulary: activity.FormatStrava, Provider: string(activity.ProviderStrava), SportType: input.ActivityType,
	})

	metrics := &value.Summary.Metrics

	metrics.Provenance = map[string]string{}
	for _, item := range []struct {
		name   string
		value  *float64
		target **float64
	}{
		{"distance", input.Distance, &metrics.Distance},
		{"elapsed", input.Elapsed, &metrics.Elapsed},
		{"timer", input.Timer, &metrics.Timer},
	} {
		if item.value != nil && common.Nonnegative(item.value) == nil {
			return common.Invalid("invalid Strava app total")
		}

		common.SetMetric(item.target, item.value, item.name, appUploadProvenance, metrics)
	}

	return nil
}
