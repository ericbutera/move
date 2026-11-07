// Package recording decodes retained Strava provider inputs into the shared recording stages.
package recording

import (
	"encoding/json"
	"io"
	"time"

	"github.com/ericbutera/move/internal/activity"
	common "github.com/ericbutera/move/internal/recording"
)

// Bundle preserves the exact provider bytes in a single reprocessable original.
type Bundle struct {
	Activity []byte `json:"activity"`
	Streams  []byte `json:"streams,omitempty"`
}
type detail struct {
	ID               int64     `json:"id"`
	Name             string    `json:"name"`
	SportType        string    `json:"sport_type"`
	Type             string    `json:"type"`
	Trainer          *bool     `json:"trainer"`
	StartDate        time.Time `json:"start_date"`
	UTCOffset        *float64  `json:"utc_offset"`
	Timezone         string    `json:"timezone"`
	Distance         *float64  `json:"distance"`
	Elapsed          *float64  `json:"elapsed_time"`
	Moving           *float64  `json:"moving_time"`
	Ascent           *float64  `json:"total_elevation_gain"`
	AverageSpeed     *float64  `json:"average_speed"`
	MaxSpeed         *float64  `json:"max_speed"`
	AverageHeartRate *float64  `json:"average_heartrate"`
	MaxHeartRate     *float64  `json:"max_heartrate"`
	AverageCadence   *float64  `json:"average_cadence"`
	AveragePower     *float64  `json:"average_watts"`
	MaxPower         *float64  `json:"max_watts"`
}
type stream struct {
	Data []json.RawMessage `json:"data"`
}

// Decode creates native observations only; detail, summary and publication use the shared DAG.
func Decode(reader io.Reader, source activity.Import) (activity.Recording, error) {
	var input envelope

	decoder := json.NewDecoder(io.LimitReader(reader, activity.MaxFileBytes+1))
	if err := decoder.Decode(&input); err != nil {
		return activity.Recording{}, common.Invalid("invalid Strava JSON")
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		return activity.Recording{}, common.Invalid("trailing Strava JSON content")
	}

	if input.Metadata != nil || input.Data != nil {
		if input.Activity != nil || input.Streams != nil {
			return activity.Recording{}, common.Invalid("ambiguous Strava JSON shape")
		}

		return decodeAppUpload(input, source)
	}

	return decodeBundle(input.Bundle, source)
}

type envelope struct {
	Bundle

	Metadata json.RawMessage `json:"metadata"`
	Data     json.RawMessage `json:"data"`
}

func decodeBundle(bundle Bundle, source activity.Import) (activity.Recording, error) {
	var input detail
	if err := json.Unmarshal(bundle.Activity, &input); err != nil || input.ID <= 0 || input.StartDate.IsZero() {
		return activity.Recording{}, common.Invalid("invalid Strava activity")
	}

	value := common.New(source)
	value.Summary.Title = input.Name
	value.Summary.StartedAt = new(input.StartDate.UTC())

	if input.UTCOffset != nil {
		offset, err := utcOffsetSeconds(*input.UTCOffset)
		if err != nil {
			return activity.Recording{}, err
		}

		value.Summary.UTCOffsetSeconds = new(offset)
	}

	if input.Timezone != "" {
		value.Summary.Timezone = new(input.Timezone)
	}

	value.SetType(activity.TypeFields{
		Vocabulary: "strava",
		Provider:   "strava",
		SportType:  input.SportType,
		LegacyType: input.Type,
		Trainer:    input.Trainer,
	})

	value.Summary.Metrics = input.metrics()
	if input.Elapsed != nil {
		value.Summary.EndedAt = new(input.StartDate.Add(time.Duration(*input.Elapsed * float64(time.Second))))
	}

	samples, err := decodeStreams(bundle.Streams, input.StartDate)
	if err != nil {
		return activity.Recording{}, err
	}

	value.Samples = samples
	if err := common.Prepare(&value); err != nil {
		return activity.Recording{}, err
	}

	return value, nil
}

func (input detail) metrics() activity.Metrics {
	result := activity.Metrics{
		Distance: common.Nonnegative(input.Distance),
		Elapsed:  common.Nonnegative(input.Elapsed),
		Moving:   common.Nonnegative(input.Moving),
		Ascent:   common.Nonnegative(input.Ascent),

		AverageSpeed: common.Nonnegative(input.AverageSpeed), MaxSpeed: common.Nonnegative(input.MaxSpeed),
		AverageHeartRate: common.Nonnegative(input.AverageHeartRate),
		MaxHeartRate:     common.Nonnegative(input.MaxHeartRate),

		AverageCadence: common.Nonnegative(input.AverageCadence),
		AveragePower:   common.Nonnegative(input.AveragePower),
		MaxPower:       common.Nonnegative(input.MaxPower),

		Provenance: map[string]string{},
	}
	for key, value := range map[string]*float64{
		"distance":           result.Distance,
		"elapsed":            result.Elapsed,
		"moving":             result.Moving,
		"ascent":             result.Ascent,
		"average_speed":      result.AverageSpeed,
		"max_speed":          result.MaxSpeed,
		"average_heart_rate": result.AverageHeartRate,
		"max_heart_rate":     result.MaxHeartRate,
		"average_cadence":    result.AverageCadence,
		"average_power":      result.AveragePower,
		"max_power":          result.MaxPower,
	} {
		if value != nil {
			result.Provenance[key] = "strava"
		}
	}

	return result
}
