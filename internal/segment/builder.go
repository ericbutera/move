package segment

import (
	"bytes"
	"encoding/xml"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrBuilderChanged = errors.New("the activity source changed; reload the builder before saving")
	ErrBuilderSize    = errors.New("choose a shorter segment to fit the 5 MiB route limit")
)

type BuilderSource struct {
	ActivityID  uuid.UUID
	RecordingID uuid.UUID
	SHA256      string
	PartNo      int
	FirstSample int
	LastSample  int
}
type BuilderPoint struct {
	SampleNo          int        `json:"sample_no"`
	Latitude          float64    `json:"latitude"`
	Longitude         float64    `json:"longitude"`
	Elevation         *float64   `json:"elevation_m"`
	Distance          *float64   `json:"distance_meters"`
	ProgressPart      int        `json:"progress_part"`
	DistanceEstimated bool       `json:"distance_estimated"`
	RecordedAt        *time.Time `json:"recorded_at"`
}
type builderGPXPoint struct {
	Latitude  string  `xml:"lat,attr"`
	Longitude string  `xml:"lon,attr"`
	Elevation *string `xml:"ele,omitempty"`
}
type builderGPX struct {
	XMLName xml.Name          `xml:"http://www.topografix.com/GPX/1/1 gpx"`
	Version string            `xml:"version,attr"`
	Creator string            `xml:"creator,attr"`
	Source  string            `xml:"metadata>desc"`
	Title   string            `xml:"trk>name"`
	Points  []builderGPXPoint `xml:"trk>trkseg>trkpt"`
}

// BuilderGPX serializes an explicit saved source window without timestamps or new geometry.
func BuilderGPX(title string, source BuilderSource, points []BuilderPoint) ([]byte, error) {
	if len(points) < 2 || points[0].SampleNo != source.FirstSample || points[len(points)-1].SampleNo != source.LastSample {
		return nil, ErrInvalid
	}
	document := builderGPX{Version: "1.1", Creator: "Move", Title: title, Source: builderIdentity(source)}
	for _, point := range points {
		row := builderGPXPoint{Latitude: strconv.FormatFloat(point.Latitude, 'f', -1, 64), Longitude: strconv.FormatFloat(point.Longitude, 'f', -1, 64)}
		if point.Elevation != nil {
			row.Elevation = new(strconv.FormatFloat(*point.Elevation, 'f', -1, 64))
		}
		document.Points = append(document.Points, row)
	}
	var output bytes.Buffer
	output.WriteString(xml.Header)
	if err := xml.NewEncoder(&output).Encode(document); err != nil {
		return nil, err
	}
	if output.Len() > MaxFileBytes {
		return nil, ErrBuilderSize
	}
	return output.Bytes(), nil
}

func builderIdentity(source BuilderSource) string {
	return strings.Join([]string{"Move activity crop", source.ActivityID.String(), source.RecordingID.String(), source.SHA256, strconv.Itoa(source.PartNo), strconv.Itoa(source.FirstSample), strconv.Itoa(source.LastSample)}, " ")
}
