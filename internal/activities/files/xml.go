package files

import (
	"context"
	"encoding/xml"
	"errors"
	"io"
	"math"
	"strconv"
	"time"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/ericbutera/move/internal/activitytypes/tcx"
)

func (parsed *extracted) parseXML(_ context.Context, reader io.Reader) error {
	decoder := xml.NewDecoder(reader)
	document := new(xmlDocument)

	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			if !document.closed || parsed.activities != 1 {
				return activities.ErrInvalidActivityFile
			}

			return nil
		}

		if err != nil {
			return err
		}

		if err = parsed.xmlToken(decoder, document, token); err != nil {
			return err
		}
	}
}

func (parsed *extracted) xmlToken(decoder *xml.Decoder, document *xmlDocument, token xml.Token) error {
	switch element := token.(type) {
	case xml.Directive:
		return activities.ErrInvalidActivityFile
	case xml.EndElement:
		if document.currentPath() == tcxPointPath {
			parsed.xmlPoint(document.latitude, document.longitude)
		}

		document.end()
	case xml.StartElement:
		if err := document.start(element); err != nil {
			return err
		}

		consumed, err := parsed.xmlElement(decoder, document, element)
		if err != nil {
			return err
		}

		if consumed {
			document.end()
		}
	default:
	}

	return nil
}

func (parsed *extracted) xmlElement(
	decoder *xml.Decoder, document *xmlDocument, element xml.StartElement,
) (bool, error) {
	if element.Name.Space != document.root.Space {
		return true, decoder.Skip()
	}

	switch document.currentPath() {
	case "gpx", gpxTrackPath + "/trkseg", "TrainingCenterDatabase", "TrainingCenterDatabase/Activities",
		tcxLapPath + "/Track", tcxPointPath + "/Position":
		return false, nil
	case gpxTrackPath, tcxActivityPath:
		return false, parsed.startXMLActivity(element)
	case tcxLapPath:
		return false, parsed.xmlLap(element)
	case gpxTrackPath + "/trkseg/trkpt":
		parsed.gpxPoint(element)

		return false, nil
	case tcxPointPath:
		document.latitude, document.longitude = "", ""

		return false, nil
	case gpxTrackPath + "/name", gpxTrackPath + "/type", gpxTrackPath + "/trkseg/trkpt/time",
		tcxActivityPath + "/Id", tcxPointPath + "/Time":
		return true, parsed.xmlScalar(decoder, element)
	case tcxLapPath + "/TotalTimeSeconds":
		return true, parsed.xmlDuration(decoder, element)
	case tcxPointPath + "/Position/LatitudeDegrees", tcxPointPath + "/Position/LongitudeDegrees":
		return true, document.coordinate(decoder, element)
	default:
		return true, decoder.Skip()
	}
}

func (parsed *extracted) startXMLActivity(element xml.StartElement) error {
	parsed.activities++
	if parsed.activities > 1 {
		return activities.ErrInvalidActivityFile
	}

	for _, attr := range element.Attr {
		if attr.Name.Space == "" && attr.Name.Local == "Sport" {
			parsed.activityValue.RawType = attr.Value
			parsed.activityValue.Type = tcx.Sport(attr.Value).ActivityType()
		}
	}

	return nil
}

func (parsed *extracted) xmlScalar(decoder *xml.Decoder, element xml.StartElement) error {
	var value string
	if err := decoder.DecodeElement(&value, &element); err != nil {
		return err
	}

	switch element.Name.Local {
	case "name":
		if parsed.activityValue.Title == "" {
			parsed.activityValue.Title = value
		}
	case "type":
		// GPX type is free text; retain it without guessing a canonical sport.
		parsed.activityValue.RawType = value
		parsed.activityValue.Type = activitytypes.Unknown
	case "Id", "time", "Time":
		return parsed.xmlTime(value)
	default:
	}

	return nil
}

func (parsed *extracted) xmlDuration(decoder *xml.Decoder, element xml.StartElement) error {
	var value string
	if err := decoder.DecodeElement(&value, &element); err != nil {
		return err
	}

	seconds, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds < 0 || seconds > float64(math.MaxInt64)/1e9 {
		return activities.ErrInvalidActivityFile
	}

	if parsed.lapStart.IsZero() {
		return activities.ErrInvalidActivityFile
	}

	parsed.timestamp(parsed.lapStart.Add(time.Duration(seconds * float64(time.Second))))

	return nil
}

func (parsed *extracted) xmlLap(element xml.StartElement) error {
	parsed.lapStart = time.Time{}

	for _, attr := range element.Attr {
		if attr.Name.Space != "" || attr.Name.Local != "StartTime" {
			continue
		}

		timestamp, err := time.Parse(time.RFC3339Nano, attr.Value)
		if err != nil {
			return activities.ErrInvalidActivityFile
		}

		parsed.lapStart = timestamp

		return parsed.xmlTime(attr.Value)
	}

	return activities.ErrInvalidActivityFile
}

func (parsed *extracted) xmlTime(value string) error {
	if value == "" {
		return nil
	}

	timestamp, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return err
	}

	if parsed.activityValue.Timezone == "" {
		parsed.activityValue.Timezone = timestamp.Format("-07:00")
	}

	parsed.timestamp(timestamp)

	return nil
}

func (parsed *extracted) gpxPoint(element xml.StartElement) {
	var latitude, longitude string

	for _, attr := range element.Attr {
		if attr.Name.Space != "" {
			continue
		}

		switch attr.Name.Local {
		case "lat":
			latitude = attr.Value
		case "lon":
			longitude = attr.Value
		default:
		}
	}

	parsed.xmlPoint(latitude, longitude)
}

func (parsed *extracted) xmlPoint(latitude, longitude string) {
	lat, latErr := strconv.ParseFloat(latitude, 64)

	lon, lonErr := strconv.ParseFloat(longitude, 64)
	if latErr == nil && lonErr == nil {
		parsed.point(lat, lon)
	}
}
