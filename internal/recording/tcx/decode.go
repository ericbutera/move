package tcx

import (
	"encoding/xml"
	"io"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
)

type point struct {
	Time     string `xml:"Time"`
	Position struct {
		Latitude  *float64 `xml:"LatitudeDegrees"`
		Longitude *float64 `xml:"LongitudeDegrees"`
	} `xml:"Position"`
	Elevation  *float64 `xml:"AltitudeMeters"`
	Distance   *float64 `xml:"DistanceMeters"`
	HeartRate  *float64 `xml:"HeartRateBpm>Value"`
	Cadence    *float64 `xml:"Cadence"`
	Extensions struct {
		TPX struct {
			Watts   *float64 `xml:"Watts"`
			Speed   *float64 `xml:"Speed"`
			Cadence *float64 `xml:"RunCadence"`
		} `xml:"TPX"`
	} `xml:"Extensions"`
}

type lap struct {
	Start    string   `xml:"StartTime,attr"`
	Elapsed  *float64 `xml:"TotalTimeSeconds"`
	Distance *float64 `xml:"DistanceMeters"`
	Tracks   []struct {
		Points []point `xml:"Trackpoint"`
	} `xml:"Track"`
}

type document struct {
	XMLName    xml.Name `xml:"http://www.garmin.com/xmlschemas/TrainingCenterDatabase/v2 TrainingCenterDatabase"`
	Activities []struct {
		Sport string `xml:"Sport,attr"`
		ID    string `xml:"Id"`
		Laps  []lap  `xml:"Lap"`
	} `xml:"Activities>Activity"`
}

// Decode retains session time, lap totals and sensor-only trackpoints.
func Decode(reader io.Reader, source activity.Import) (activity.Recording, error) {
	return recording.Complete(DecodeSamples(reader, source))
}

// DecodeSamples decodes and validates native observations; aggregate derivation is a separate DAG stage.
func DecodeSamples(reader io.Reader, source activity.Import) (activity.Recording, error) {
	var input document
	if err := recording.DecodeXML(reader, &input); err != nil {
		return activity.Recording{}, err
	}

	if len(input.Activities) != 1 {
		return activity.Recording{}, recording.Invalid("expected one recorded activity")
	}

	session := input.Activities[0]
	result := builder{Recording: recording.New(source)}
	result.SetType(activity.TypeFields{Vocabulary: activity.FormatTCX, Sport: session.Sport})

	start, err := recording.ParseTime(session.ID, &result.Summary)
	if err != nil {
		return activity.Recording{}, err
	}

	result.Summary.StartedAt = recording.TimePointer(start)

	for _, lap := range session.Laps {
		if err := result.append(lap); err != nil {
			return activity.Recording{}, err
		}
	}

	if len(result.Laps) == 0 {
		return activity.Recording{}, recording.Invalid("recording has no laps")
	}

	result.summarize()

	if err := recording.Prepare(&result.Recording); err != nil {
		return activity.Recording{}, err
	}

	return result.Recording, nil
}

type builder struct{ activity.Recording }

func (result *builder) append(source lap) error {
	start, err := recording.ParseTime(source.Start, &result.Summary)
	if err != nil {
		return err
	}

	if result.Summary.StartedAt == nil {
		result.Summary.StartedAt = recording.TimePointer(start)
	}

	lap := activity.Lap{StartedAt: recording.TimePointer(start), FirstSample: len(result.Samples)}

	lap.Metrics = activity.Metrics{
		Timer:    recording.Nonnegative(source.Elapsed),
		Distance: recording.Nonnegative(source.Distance),
	}
	for _, track := range source.Tracks {
		for index, point := range track.Points {
			instant, timeErr := recording.ParseTime(point.Time, &result.Summary)
			if timeErr != nil {
				return timeErr
			}

			lat, lon := recording.Coordinate(point.Position.Latitude, point.Position.Longitude)

			cadence := point.Cadence
			if cadence == nil {
				cadence = point.Extensions.TPX.Cadence
			}

			result.Samples = append(result.Samples, activity.Sample{
				Time: recording.TimePointer(instant), Latitude: lat, Longitude: lon, Elevation: recording.Number(point.Elevation),
				Distance: recording.Nonnegative(point.Distance), HeartRate: recording.Nonnegative(point.HeartRate),
				Cadence: recording.Nonnegative(cadence),
				Power:   recording.Nonnegative(point.Extensions.TPX.Watts),
				Speed:   recording.Nonnegative(point.Extensions.TPX.Speed), Break: index == 0,
			})
			if !instant.IsZero() {
				lap.EndedAt = recording.TimePointer(instant)
			}

			if len(result.Samples) > recording.MaxSamples {
				return recording.Invalid("too many samples")
			}
		}
	}

	lap.SampleCount = len(result.Samples) - lap.FirstSample
	result.Laps = append(result.Laps, lap)

	return nil
}

func (result *builder) summarize() {
	var distance, elapsed float64

	hasDistance, hasElapsed := true, true

	for _, lap := range result.Laps {
		if lap.Metrics.Distance == nil {
			hasDistance = false
		} else {
			distance += *lap.Metrics.Distance
		}

		if lap.Metrics.Timer == nil {
			hasElapsed = false
		} else {
			elapsed += *lap.Metrics.Timer
		}
	}

	metrics := &result.Summary.Metrics

	metrics.Provenance = map[string]string{}
	if hasDistance {
		recording.SetMetric(&metrics.Distance, &distance, "distance", "recorded-laps", metrics)
	}

	if hasElapsed {
		recording.SetMetric(&metrics.Timer, &elapsed, "timer", "recorded-laps", metrics)
	}
}
