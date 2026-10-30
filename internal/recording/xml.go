package recording

import (
	"encoding/xml"
	"errors"
	"io"
	"math"
	"strconv"
	"time"

	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/recording/tcx"
)

func (parsed *extracted) readXML(reader io.Reader) error {
	decoder := xml.NewDecoder(reader)
	document := xmlDocument{}

	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			if !document.closed || parsed.activities == 0 {
				return importer.ErrInvalidSource
			}

			return nil
		}

		if err != nil {
			return err
		}

		if _, directive := token.(xml.Directive); directive {
			return importer.ErrInvalidSource
		}

		if end, ok := token.(xml.EndElement); ok && end.Name.Local == document.root {
			document.closed = true
		}

		element, ok := token.(xml.StartElement)
		if !ok {
			continue
		}

		if err = document.start(element); err != nil {
			return err
		}

		if err = parsed.xmlElement(decoder, element); err != nil {
			return err
		}
	}
}

func (parsed *extracted) xmlElement(decoder *xml.Decoder, element xml.StartElement) error {
	switch element.Name.Local {
	case "trk", "Activity":
		return parsed.startXMLActivity(element)
	case "trkpt":
		return parsed.gpxPoint(decoder, element)
	case "Trackpoint":
		return parsed.tcxPoint(decoder, element)
	case "name", "type", "Id":
		return parsed.xmlScalar(decoder, element)
	case "TotalTimeSeconds":
		return parsed.xmlDuration(decoder, element)
	case "Lap":
		return parsed.xmlLap(element)
	default:
		return nil
	}
}

func (parsed *extracted) startXMLActivity(element xml.StartElement) error {
	parsed.activities++
	if parsed.activities > 1 {
		return importer.ErrInvalidSource
	}

	for _, attr := range element.Attr {
		if attr.Name.Local == "Sport" {
			parsed.metadataValue.RawType = attr.Value
			parsed.metadataValue.Type = activitytypes.FromTCX(tcx.Sport(attr.Value))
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
		if parsed.metadataValue.Title == "" {
			parsed.metadataValue.Title = value
		}
	case "type":
		// GPX type is free text; retain it without guessing a canonical sport.
		parsed.metadataValue.RawType = value
		parsed.metadataValue.Type = activitytypes.Unknown
	case "Id":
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
		return importer.ErrInvalidSource
	}

	if parsed.lapStart.IsZero() {
		return importer.ErrInvalidSource
	}

	parsed.timestamp(parsed.lapStart.Add(time.Duration(seconds * float64(time.Second))))

	return nil
}

func (parsed *extracted) xmlLap(element xml.StartElement) error {
	for _, attr := range element.Attr {
		if attr.Name.Local != "StartTime" {
			continue
		}

		timestamp, err := time.Parse(time.RFC3339Nano, attr.Value)
		if err != nil {
			return importer.ErrInvalidSource
		}

		parsed.lapStart = timestamp

		return parsed.xmlTime(attr.Value)
	}

	return nil
}

func (parsed *extracted) xmlTime(value string) error {
	if value == "" {
		return nil
	}

	timestamp, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return err
	}

	if parsed.metadataValue.Timezone == "" {
		parsed.metadataValue.Timezone = timestamp.Format("-07:00")
	}

	parsed.timestamp(timestamp)

	return nil
}

func (parsed *extracted) gpxPoint(decoder *xml.Decoder, element xml.StartElement) error {
	var point struct {
		Latitude  string `xml:"lat,attr"`
		Longitude string `xml:"lon,attr"`
		Time      string `xml:"time"`
	}
	if err := decoder.DecodeElement(&point, &element); err != nil {
		return err
	}

	lat, latErr := strconv.ParseFloat(point.Latitude, 64)

	lon, lonErr := strconv.ParseFloat(point.Longitude, 64)
	if latErr == nil && lonErr == nil {
		parsed.point(lat, lon)
	}

	return parsed.xmlTime(point.Time)
}

func (parsed *extracted) tcxPoint(decoder *xml.Decoder, element xml.StartElement) error {
	var point struct {
		Time     string `xml:"Time"`
		Position struct {
			Latitude  string `xml:"LatitudeDegrees"`
			Longitude string `xml:"LongitudeDegrees"`
		} `xml:"Position"`
	}
	if err := decoder.DecodeElement(&point, &element); err != nil {
		return err
	}

	lat, latErr := strconv.ParseFloat(point.Position.Latitude, 64)

	lon, lonErr := strconv.ParseFloat(point.Position.Longitude, 64)
	if latErr == nil && lonErr == nil {
		parsed.point(lat, lon)
	}

	return parsed.xmlTime(point.Time)
}

type xmlDocument struct {
	root   string
	closed bool
}

func (document *xmlDocument) start(element xml.StartElement) error {
	if document.closed {
		return importer.ErrInvalidSource
	}

	if document.root != "" {
		return nil
	}

	name := element.Name.Local
	if name != "gpx" && name != "TrainingCenterDatabase" {
		return importer.ErrInvalidSource
	}

	document.root = name

	return nil
}
