package segmentviews

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

func (repository *Repository) Route(ctx context.Context, owner, id uuid.UUID,
) (result []segment.Point, resultErr error) {
	if err := repository.authorize(ctx, owner, id); err != nil {
		return nil, err
	}

	rows, err := repository.client.QueryContext(ctx, `SELECT latitude,longitude,elevation_m FROM
 segment_points WHERE segment_id=$1 ORDER BY point_no LIMIT 100000`, id)
	if err != nil {
		return nil, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = []segment.Point{}

	for rows.Next() {
		var point segment.Point
		if err := rows.Scan(&point.Latitude, &point.Longitude, &point.Elevation); err != nil {
			return nil, err
		}

		result = append(result, point)
	}

	return result, rows.Err()
}
