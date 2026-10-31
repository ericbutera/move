package files

import (
	"encoding/xml"
	"strings"

	"github.com/ericbutera/move/internal/activities"
)

const (
	//revive:disable-next-line:unsecure-url-scheme GPX prescribes this namespace identifier; it is never fetched.
	gpxNamespace = "http://www.topografix.com/GPX/1/1"
	//revive:disable-next-line:unsecure-url-scheme TCX prescribes this namespace identifier; it is never fetched.
	tcxNamespace    = "http://www.garmin.com/xmlschemas/TrainingCenterDatabase/v2"
	gpxTrackPath    = "gpx/trk"
	tcxActivityPath = "TrainingCenterDatabase/Activities/Activity"
	tcxLapPath      = tcxActivityPath + "/Lap"
	tcxPointPath    = tcxLapPath + "/Track/Trackpoint"
)

type xmlDocument struct {
	root                xml.Name
	path                []string
	closed              bool
	latitude, longitude string
}

func (document *xmlDocument) start(element xml.StartElement) error {
	if document.closed {
		return activities.ErrInvalidActivityFile
	}

	if document.root.Local == "" {
		if !supportedXMLRoot(element.Name) {
			return activities.ErrInvalidActivityFile
		}

		document.root = element.Name
	}

	document.path = append(document.path, element.Name.Local)

	return nil
}

func supportedXMLRoot(name xml.Name) bool {
	switch name.Local {
	case "gpx":
		return name.Space == "" || name.Space == gpxNamespace
	case "TrainingCenterDatabase":
		return name.Space == "" || name.Space == tcxNamespace
	default:
		return false
	}
}

func (document *xmlDocument) currentPath() string { return strings.Join(document.path, "/") }

func (document *xmlDocument) end() {
	document.path = document.path[:len(document.path)-1]
	document.closed = len(document.path) == 0
}

func (document *xmlDocument) coordinate(decoder *xml.Decoder, element xml.StartElement) error {
	var value string
	if err := decoder.DecodeElement(&value, &element); err != nil {
		return err
	}

	if element.Name.Local == "LatitudeDegrees" {
		document.latitude = value
	} else {
		document.longitude = value
	}

	return nil
}
