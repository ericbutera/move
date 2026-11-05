package heatmap

import "encoding/json"

// DecodeLines retains every line when clipping also produces isolated boundary points.
// All returned parts belong to one activity and must be rasterized together.
func DecodeLines(raw []byte) ([][][]float64, error) {
	var value struct {
		Type        string            `json:"type"`
		Coordinates json.RawMessage   `json:"coordinates"`
		Geometries  []json.RawMessage `json:"geometries"`
	}
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}

	switch value.Type {
	case "LineString":
		var line [][]float64
		if err := json.Unmarshal(value.Coordinates, &line); err != nil {
			return nil, err
		}

		return [][][]float64{line}, nil
	case "MultiLineString":
		var lines [][][]float64
		if err := json.Unmarshal(value.Coordinates, &lines); err != nil {
			return nil, err
		}

		return lines, nil
	case "GeometryCollection":
		return collectionLines(value.Geometries)
	default:
		return nil, nil
	}
}

func collectionLines(geometries []json.RawMessage) ([][][]float64, error) {
	var result [][][]float64

	for _, geometry := range geometries {
		lines, err := DecodeLines(geometry)
		if err != nil {
			return nil, err
		}

		result = append(result, lines...)
	}

	return result, nil
}
