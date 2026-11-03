package activities

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// RouteParts reads only the recording selected by the service's ownership lookup.
func (repository *Repository) RouteParts(ctx context.Context, recordingID uuid.UUID,
) (result activity.Route, resultErr error) {
	rows, err := repository.client.QueryContext(ctx, `SELECT ST_AsGeoJSON(route) FROM route_parts
 WHERE recording_id=$1 AND
 (SELECT sum(ST_NPoints(route)) FROM route_parts WHERE recording_id=$1)<=100000
 ORDER BY part_no LIMIT 1001`, recordingID)
	if err != nil {
		return result, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result.Parts = []activity.RoutePart{}

	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return result, err
		}

		var geometry struct {
			Coordinates [][2]float64 `json:"coordinates"`
		}
		if err := json.Unmarshal([]byte(raw), &geometry); err != nil {
			return result, err
		}

		part := activity.RoutePart{Points: make([]activity.Coordinate, 0, len(geometry.Coordinates))}
		for _, point := range geometry.Coordinates {
			part.Points = append(part.Points, activity.Coordinate{Longitude: point[0], Latitude: point[1]})
		}

		result.Parts = append(result.Parts, part)
	}

	if len(result.Parts) > 1000 {
		return activity.Route{Parts: []activity.RoutePart{}}, nil
	}

	return result, rows.Err()
}

// addRouteAvailability batches all list IDs without loading route points.
func (repository *Repository) addRouteAvailability(ctx context.Context, summaries []activity.Saved) (resultErr error) {
	ids := make([]uuid.UUID, 0, len(summaries))
	for _, summary := range summaries {
		ids = append(ids, summary.ID)
	}

	if len(ids) == 0 {
		return nil
	}

	rows, err := repository.client.QueryContext(ctx, `SELECT a.id FROM activities a
 WHERE a.id = ANY($1) AND EXISTS (SELECT 1 FROM route_parts p WHERE p.recording_id=a.recording_id)`, ids)
	if err != nil {
		return err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	found := map[uuid.UUID]bool{}

	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return err
		}

		found[id] = true
	}

	if err := rows.Err(); err != nil {
		return err
	}

	for index := range summaries {
		summaries[index].HasRoute = found[summaries[index].ID]
	}

	return nil
}
