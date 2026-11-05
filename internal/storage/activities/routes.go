package activities

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// RouteParts reads the saved display and its write-time availability together.
// Unavailable geometry is never serialized or replaced by a truncated route.
func (repository *Repository) RouteParts(ctx context.Context, recordingID uuid.UUID,
) (result activity.Route, resultErr error) {
	result = activity.Route{Status: "empty", Parts: []activity.RoutePart{}}

	rows, err := repository.client.QueryContext(ctx, `SELECT status,unavailable_reason,simplified,
 CASE WHEN status='ready' THEN ST_AsGeoJSON(route,15) END
 FROM recording_route_displays WHERE recording_id=$1`, recordingID)
	if err != nil {
		return result, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if rows.Next() {
		var raw *string
		if err := rows.Scan(&result.Status, &result.UnavailableReason, &result.Simplified, &raw); err != nil {
			return result, err
		}

		if raw != nil {
			result.Parts, err = decodeRouteGeometry(*raw)
		}
	}

	return result, errors.Join(err, rows.Err())
}

func routePart(coordinates [][2]float64) activity.RoutePart {
	part := activity.RoutePart{Points: make([]activity.Coordinate, 0, len(coordinates))}
	for _, point := range coordinates {
		part.Points = append(part.Points, activity.Coordinate{Longitude: point[0], Latitude: point[1]})
	}

	return part
}

// addRouteAvailability reads retained-source availability, even when its display is unavailable.
func (repository *Repository) addRouteAvailability(ctx context.Context, summaries []activity.Saved) (resultErr error) {
	ids := make([]uuid.UUID, 0, len(summaries))
	for _, summary := range summaries {
		ids = append(ids, summary.ID)
	}

	if len(ids) == 0 {
		return nil
	}

	rows, err := repository.client.QueryContext(ctx, `SELECT a.id FROM activities a
 JOIN recording_route_displays d ON d.recording_id=a.recording_id
 WHERE a.id=ANY($1) AND d.source_part_count>0`, ids)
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
