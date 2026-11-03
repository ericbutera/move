package tcx

import "encoding/xml"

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
	AverageHeartRate *float64 `xml:"AverageHeartRateBpm>Value"`
	MaxHeartRate     *float64 `xml:"MaximumHeartRateBpm>Value"`
	Start            string   `xml:"StartTime,attr"`
	Elapsed          *float64 `xml:"TotalTimeSeconds"`
	Distance         *float64 `xml:"DistanceMeters"`
	Tracks           []track  `xml:"Track"`
}

type track struct {
	Points []point `xml:"Trackpoint"`
}

type session struct {
	Sport string `xml:"Sport,attr"`
	ID    string `xml:"Id"`
	Laps  []lap  `xml:"Lap"`
}

type course struct {
	Name   string  `xml:"Name"`
	Tracks []track `xml:"Track"`
}

type document struct {
	XMLName    xml.Name  `xml:"http://www.garmin.com/xmlschemas/TrainingCenterDatabase/v2 TrainingCenterDatabase"`
	Activities []session `xml:"Activities>Activity"`
	Courses    []course  `xml:"Courses>Course"`
}
