package recording

import (
	"encoding/json"
	"time"

	"github.com/ericbutera/move/internal/activity"
	common "github.com/ericbutera/move/internal/recording"
)

func decodeStreams(data []byte, start time.Time) ([]activity.Sample, error) {
	if len(data) == 0 {
		return nil, nil
	}

	var streams map[string]stream
	if err := json.Unmarshal(data, &streams); err != nil {
		return nil, common.Invalid("invalid Strava streams")
	}

	count := len(streams["time"].Data)
	if count > common.MaxSamples {
		return nil, common.Invalid("too many Strava samples")
	}

	for _, value := range streams {
		if len(value.Data) != count {
			return nil, common.Invalid("unaligned Strava streams")
		}
	}

	result := make([]activity.Sample, 0, count)

	var previous float64 = -1

	for index := range count {
		elapsed := number(streams, "time", index)
		if elapsed == nil || *elapsed < previous || *elapsed < 0 {
			return nil, common.Invalid("invalid Strava sample time")
		}

		previous = *elapsed

		sample := activity.Sample{
			Time:     new(start.Add(time.Duration(*elapsed * float64(time.Second)))),
			Distance: common.Nonnegative(number(streams, "distance", index)), Elevation: number(streams, "altitude", index),
			HeartRate: common.Nonnegative(number(streams,
				"heartrate",
				index)),
			Cadence: common.Nonnegative(number(streams,
				"cadence",
				index)),

			Power: common.Nonnegative(number(streams,
				"watts",
				index)),
			Speed: common.Nonnegative(number(streams,
				"velocity_smooth",
				index)),

			Temperature: number(streams, "temp", index), Break: index == 0,
		}
		if index < len(streams["latlng"].Data) {
			var coordinate []*float64
			if json.Unmarshal(streams["latlng"].Data[index], &coordinate) != nil || len(coordinate) != 2 {
				return nil, common.Invalid("invalid Strava coordinate")
			}

			sample.Latitude, sample.Longitude = common.Coordinate(coordinate[0], coordinate[1])
		}

		result = append(result, sample)
	}

	return result, nil
}

func number(streams map[string]stream, key string, index int) *float64 {
	values := streams[key].Data
	if index >= len(values) {
		return nil
	}

	var value *float64
	if json.Unmarshal(values[index], &value) != nil {
		return nil
	}

	return common.Number(value)
}
