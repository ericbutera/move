package recording

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/ericbutera/move/internal/activity"
	common "github.com/ericbutera/move/internal/recording"
)

type appRow map[string]json.RawMessage

// appTime parses decimal Unix seconds before converting to nanoseconds. Parsing
// the absolute epoch through float64 would discard supplied submicrosecond digits.
func appTime(raw json.RawMessage) (*time.Time, error) {
	duration, err := time.ParseDuration(string(raw) + "s")
	if err != nil || duration < 0 {
		return nil, common.Invalid("invalid or out-of-range Strava app decimal timestamp")
	}

	return new(time.Unix(0, int64(duration)).UTC()), nil
}

func (row appRow) sample() (activity.Sample, error) {
	instant, err := appTime(row["time"])
	if err != nil {
		return activity.Sample{}, err
	}

	sample := activity.Sample{Time: instant}

	for name, raw := range row {
		if name == "latlng" {
			if err := appCoordinate(raw, &sample); err != nil {
				return activity.Sample{}, err
			}
		} else if name != "time" {
			if err := appMetric(name, raw, &sample); err != nil {
				return activity.Sample{}, err
			}
		}
	}

	return sample, nil
}

func appCoordinate(raw json.RawMessage, sample *activity.Sample) error {
	var coordinate []*float64
	if err := json.Unmarshal(raw, &coordinate); err != nil || (coordinate != nil && len(coordinate) != 2) {
		return common.Invalid("invalid Strava app coordinate")
	}

	if coordinate != nil {
		sample.Latitude, sample.Longitude = common.Coordinate(coordinate[0], coordinate[1])
	}

	return nil
}

func appMetric(name string, raw json.RawMessage, sample *activity.Sample) error {
	var value *float64
	if err := json.Unmarshal(raw, &value); err != nil {
		return common.Invalid("invalid Strava app measurement")
	}

	switch name {
	case "elevation":
		sample.Elevation = common.Number(value)
	case "speed":
		sample.Speed = common.Nonnegative(value)
	case "distance":
		sample.Distance = common.Nonnegative(value)
	}

	return nil
}

func (row appRow) event() (activity.Event, error) {
	instant, err := appTime(row["time"])
	if err != nil {
		return activity.Event{}, err
	}

	var kind *int
	if err := json.Unmarshal(row["pause_type"], &kind); err != nil || kind == nil || *kind < 0 {
		return activity.Event{}, common.Invalid("invalid Strava app pause marker")
	}

	return activity.Event{Time: instant, Kind: "strava/pause_type", Type: strconv.Itoa(*kind)}, nil
}
