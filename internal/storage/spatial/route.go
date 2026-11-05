package spatial

import (
	"encoding/json"

	"github.com/ericbutera/move/internal/activity"
)

// EncodeRoute uses GeoJSON only as the PostGIS wire format for typed geometry.
func EncodeRoute(route activity.Route) ([]byte, error) {
	coordinates := make([][][2]float64, 0, len(route.Parts))
	for _, part := range route.Parts {
		points := make([][2]float64, 0, len(part.Points))
		for _, point := range part.Points {
			points = append(points, [2]float64{point.Longitude, point.Latitude})
		}

		coordinates = append(coordinates, points)
	}

	return json.Marshal(struct {
		Type        string         `json:"type"`
		Coordinates [][][2]float64 `json:"coordinates"`
	}{Type: "MultiLineString", Coordinates: coordinates})
}
