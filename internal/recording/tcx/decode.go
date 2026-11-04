package tcx

import (
	"io"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
)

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

	if len(input.Activities)+len(input.Courses) != 1 {
		return activity.Recording{}, recording.Invalid("expected one activity or course")
	}

	result := builder{Recording: recording.New(source)}
	result.SetType(activity.TypeFields{Vocabulary: activity.FormatTCX})

	if len(input.Courses) == 1 {
		result.Kind = activity.KindRoute

		result.Summary.Title = input.Courses[0].Name
		for _, track := range input.Courses[0].Tracks {
			if err := result.appendTrack(track); err != nil {
				return activity.Recording{}, err
			}
		}

		if len(result.Samples) == 0 {
			return activity.Recording{}, recording.Invalid("course has no samples")
		}
	} else if err := result.appendSession(input.Activities[0]); err != nil {
		return activity.Recording{}, err
	}

	if err := recording.Prepare(&result.Recording); err != nil {
		return activity.Recording{}, err
	}

	return result.Recording, nil
}

type builder struct{ activity.Recording }

func (result *builder) appendSession(source session) error {
	result.SetType(activity.TypeFields{Vocabulary: activity.FormatTCX, Sport: source.Sport})

	start, err := recording.ParseTime(source.ID, &result.Summary)
	if err != nil {
		return err
	}

	result.Summary.StartedAt = recording.TimePointer(start)
	for _, lap := range source.Laps {
		if err := result.append(lap); err != nil {
			return err
		}
	}

	if result.Summary.StartedAt == nil {
		for _, lap := range result.Laps {
			if lap.StartedAt != nil && (result.Summary.StartedAt == nil || lap.StartedAt.Before(*result.Summary.StartedAt)) {
				result.Summary.StartedAt = lap.StartedAt
			}
		}
	}

	if len(result.Laps) == 0 {
		return recording.Invalid("recording has no laps")
	}

	return nil
}

func (result *builder) appendTrack(track track) error {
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

		if len(result.Samples) > recording.MaxSamples {
			return recording.Invalid("too many samples")
		}
	}

	return nil
}
