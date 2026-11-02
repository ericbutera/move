package gpx

import (
	"encoding/xml"
	"io"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
)

type point struct {
	Latitude   *float64   `xml:"lat,attr"`
	Longitude  *float64   `xml:"lon,attr"`
	Elevation  *float64   `xml:"ele"`
	Time       string     `xml:"time"`
	Extensions extensions `xml:"extensions"`
}

type track struct {
	Name     string `xml:"name"`
	Sport    string `xml:"type"`
	Segments []struct {
		Points []point `xml:"trkpt"`
	} `xml:"trkseg"`
}

type document struct {
	XMLName xml.Name
	Version string  `xml:"version,attr"`
	Tracks  []track `xml:"trk"`
	Routes  []struct {
		Name   string  `xml:"name"`
		Sport  string  `xml:"type"`
		Points []point `xml:"rtept"`
	} `xml:"rte"`
}

// Decode accepts one track or route, retaining untimed geometry and segment breaks.
func Decode(reader io.Reader, source activity.Import) (activity.Recording, error) {
	return recording.Complete(DecodeSamples(reader, source))
}

// DecodeSamples decodes and validates native observations; aggregate derivation is a separate DAG stage.
func DecodeSamples(reader io.Reader, source activity.Import) (activity.Recording, error) {
	var input document
	if err := recording.DecodeXML(reader, &input); err != nil {
		return activity.Recording{}, err
	}

	if !input.supported() {
		return activity.Recording{}, recording.Invalid("expected GPX 1.0 or 1.1")
	}

	if len(input.Tracks)+len(input.Routes) != 1 {
		return activity.Recording{}, recording.Invalid("expected one track or route")
	}

	result := builder{Recording: recording.New(source)}

	if len(input.Tracks) == 1 {
		track := input.Tracks[0]

		result.Summary.Title = track.Name
		result.SetType(activity.TypeFields{Vocabulary: activity.FormatGPX, Sport: track.Sport})

		for _, segment := range track.Segments {
			if err := result.append(segment.Points); err != nil {
				return activity.Recording{}, err
			}
		}
	} else {
		result.Summary.Title = input.Routes[0].Name
		result.SetType(activity.TypeFields{Vocabulary: activity.FormatGPX, Sport: input.Routes[0].Sport})

		result.Kind = activity.KindRoute
		if err := result.append(input.Routes[0].Points); err != nil {
			return activity.Recording{}, err
		}
	}

	if len(result.Samples) == 0 {
		return activity.Recording{}, recording.Invalid("recording has no samples")
	}

	if err := recording.Prepare(&result.Recording); err != nil {
		return activity.Recording{}, err
	}

	return result.Recording, nil
}

type builder struct{ activity.Recording }

func (result *builder) append(points []point) error {
	for index, point := range points {
		instant, err := recording.ParseTime(point.Time, &result.Summary)
		if err != nil {
			return err
		}

		lat, lon := recording.Coordinate(point.Latitude, point.Longitude)

		result.Samples = append(result.Samples, activity.Sample{
			Time: recording.TimePointer(instant), Latitude: lat, Longitude: lon, Elevation: recording.Number(point.Elevation),
			HeartRate:   recording.Nonnegative(point.Extensions.Sensors.HeartRate),
			Cadence:     recording.Nonnegative(point.Extensions.Sensors.Cadence),
			Power:       recording.Nonnegative(point.Extensions.Power),
			Temperature: recording.Number(point.Extensions.Sensors.Temperature),
			Break:       index == 0,
		})
		if len(result.Samples) > recording.MaxSamples {
			return recording.Invalid("too many samples")
		}
	}

	return nil
}

func (input document) supported() bool {
	// These published namespace identifiers are not HTTP network requests.
	//revive:disable-next-line:unsecure-url-scheme
	const namespace11 = "http://www.topografix.com/GPX/1/1"
	//revive:disable-next-line:unsecure-url-scheme
	const namespace10 = "http://www.topografix.com/GPX/1/0"

	if input.XMLName.Local != "gpx" {
		return false
	}

	switch input.Version {
	case "1.1":
		return input.XMLName.Space == namespace11
	case "1.0":
		return input.XMLName.Space == namespace10
	default:
		return false
	}
}

type sensors struct {
	HeartRate   *float64 `xml:"hr"`
	Cadence     *float64 `xml:"cad"`
	Temperature *float64 `xml:"atemp"`
}

type extensions struct {
	Sensors sensors  `xml:"TrackPointExtension"`
	Power   *float64 `xml:"power"`
}
