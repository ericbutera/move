package activities

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// Route reads bounded selected geometry after checking ownership. It never parses an original.
func (repository *Repository) Route(ctx context.Context, owner, id uuid.UUID,
) (result activity.Route, resultErr error) {
	if _, err := repository.Get(ctx, owner, id); err != nil {
		return result, err
	}

	rows, err := repository.client.QueryContext(ctx, `SELECT ST_AsGeoJSON(p.route)
 FROM route_parts p JOIN activities a ON a.recording_id=p.recording_id
 WHERE a.id=$1 AND a.user_pid=$2 AND
 (SELECT sum(ST_NPoints(r.route)) FROM route_parts r WHERE r.recording_id=a.recording_id)<=100000
 ORDER BY p.part_no LIMIT 1001`, id, owner)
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
func (repository *Repository) addRouteAvailability(ctx context.Context, page *activity.Page) (resultErr error) {
	ids := make([]uuid.UUID, 0, len(page.Activities))
	for _, saved := range page.Activities {
		ids = append(ids, saved.ID)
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

	for index := range page.Activities {
		page.Activities[index].HasRoute = found[page.Activities[index].ID]
	}

	return nil
}
