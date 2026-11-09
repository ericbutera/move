package segment

import (
	"math"
	"strings"
)

const CollectionFormat = "segment-collection"

type TransferPoint struct {
	Latitude  float64  `json:"latitude"`
	Longitude float64  `json:"longitude"`
	Elevation *float64 `json:"elevation"`
}
type TransferEntry struct {
	Key    string          `json:"key,omitempty"`
	Title  string          `json:"title"`
	Mode   string          `json:"mode"          enum:"xc,dh"`
	Points []TransferPoint `json:"points"`
}
type Collection struct {
	Format     string          `json:"format"                enum:"segment-collection"`
	Segments   []TransferEntry `json:"segments"`
	NextCursor string          `json:"next_cursor,omitempty"`
}

func (entry TransferEntry) Validate() error {
	title := strings.TrimSpace(entry.Title)
	if len([]rune(title)) == 0 || len([]rune(title)) > 255 {
		return ErrInvalid
	}

	if entry.Mode != "xc" && entry.Mode != "dh" {
		return ErrInvalid
	}

	if len(entry.Points) < 2 || len(entry.Points) > 100000 {
		return ErrInvalid
	}

	for _, point := range entry.Points {
		if !point.valid() {
			return ErrInvalid
		}
	}

	if !entry.distinct() {
		return ErrInvalid
	}

	return nil
}

func (point TransferPoint) valid() bool {
	if !finite(point.Latitude) || math.Abs(point.Latitude) > 90 {
		return false
	}

	if !finite(point.Longitude) || math.Abs(point.Longitude) > 180 {
		return false
	}

	return point.Elevation == nil || finite(*point.Elevation)
}

func (entry TransferEntry) distinct() bool {
	for _, point := range entry.Points {
		if point.Latitude != entry.Points[0].Latitude || point.Longitude != entry.Points[0].Longitude {
			return true
		}
	}

	return false
}
func finite(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }

// Matches compares exact ordered geometry, allowing titles and elevation enrichment to differ.
func (entry TransferEntry) Matches(mode string, points []Point) bool {
	if entry.Mode != mode || len(entry.Points) != len(points) {
		return false
	}

	for index, point := range points {
		other := entry.Points[index]
		if point.Latitude != other.Latitude || point.Longitude != other.Longitude {
			return false
		}
	}

	return true
}

func TransferFrom(saved SavedSegment, points []Point) TransferEntry {
	entry := TransferEntry{Key: saved.ID.String(), Title: saved.Title, Mode: saved.Mode, Points: make([]TransferPoint, 0, len(points))}
	for _, point := range points {
		entry.Points = append(entry.Points, TransferPoint{point.Latitude, point.Longitude, point.Elevation})
	}

	return entry
}

// GPX retains the transfer as an ordinary route source. Metadata is applied separately.
func (entry TransferEntry) GPX() ([]byte, error) {
	if err := entry.Validate(); err != nil {
		return nil, err
	}

	points := make([]BuilderPoint, 0, len(entry.Points))
	for index, point := range entry.Points {
		points = append(points, BuilderPoint{SampleNo: index, Latitude: point.Latitude, Longitude: point.Longitude, Elevation: point.Elevation})
	}
	// Stable source bytes make retries independent of editable names.
	return BuilderGPX("Transferred segment "+entry.Mode, BuilderSource{FirstSample: 0, LastSample: len(points) - 1}, points)
}
