package activities

import (
	"encoding/json"

	"github.com/ericbutera/move/internal/activity"
)

func decodeRouteGeometry(encoded string) ([]activity.RoutePart, error) {
	var geometry struct {
		Coordinates [][][2]float64 `json:"coordinates"`
	}
	if err := json.Unmarshal([]byte(encoded), &geometry); err != nil {
		return nil, err
	}

	parts := make([]activity.RoutePart, 0, len(geometry.Coordinates))
	for _, coordinates := range geometry.Coordinates {
		parts = append(parts, routePart(coordinates))
	}

	return parts, nil
}
