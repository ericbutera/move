package activities

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// RouteParts reads a bounded saved display in one snapshot, including its availability.
// Counts guard serialization before any geometry leaves PostgreSQL. No read derives geometry.
func (repository *Repository) RouteParts(ctx context.Context, recordingID uuid.UUID,
) (result activity.Route, resultErr error) {
	rows, err := repository.client.QueryContext(ctx, `WITH sizes AS (
 SELECT count(*) part_count,COALESCE(sum(ST_NPoints(COALESCE(display_route,route))),0) point_count,
 COALESCE(bool_or(display_route IS NOT NULL),false) simplified FROM route_parts WHERE recording_id=$1
 )
 SELECT sizes.part_count,sizes.point_count,sizes.simplified,ST_AsGeoJSON(COALESCE(p.display_route,p.route))
 FROM sizes LEFT JOIN route_parts p
 ON p.recording_id=$1 AND sizes.part_count<=$2 AND sizes.point_count<=$3
 ORDER BY p.part_no`, recordingID, activity.MaxRouteDisplayParts, activity.MaxRouteDisplayPoints)
	if err != nil {
		return result, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		var partCount, pointCount int

		var simplified bool

		var raw *string

		if err := rows.Scan(&partCount, &pointCount, &simplified, &raw); err != nil {
			return result, err
		}

		if result.Status == "" {
			result = activity.NewRouteDisplay(partCount, pointCount)
			result.Simplified = simplified
		}

		if raw != nil {
			part, err := decodeRoutePart(*raw)
			if err != nil {
				return result, err
			}

			result.Parts = append(result.Parts, part)
		}
	}

	return result, rows.Err()
}

func decodeRoutePart(raw string) (activity.RoutePart, error) {
	var geometry struct {
		Coordinates [][2]float64 `json:"coordinates"`
	}
	if err := json.Unmarshal([]byte(raw), &geometry); err != nil {
		return activity.RoutePart{}, err
	}

	return routePart(geometry.Coordinates), nil
}

func routePart(coordinates [][2]float64) activity.RoutePart {
	part := activity.RoutePart{Points: make([]activity.Coordinate, 0, len(coordinates))}
	for _, point := range coordinates {
		part.Points = append(part.Points, activity.Coordinate{Longitude: point[0], Latitude: point[1]})
	}

	return part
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
