package segments

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

// ReadPoints loads full saved geometry after the caller has authorized its definition.
func ReadPoints(ctx context.Context, client *ent.Client, id uuid.UUID,
) (result []segment.Point, resultErr error) {
	rows, err := client.QueryContext(ctx, `SELECT latitude,longitude,elevation_m,distance_meters
 FROM segment_points WHERE segment_id=$1 ORDER BY point_no LIMIT $2`, id, recording.MaxSamples+1)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = []segment.Point{}

	for rows.Next() {
		var point segment.Point
		if err := rows.Scan(&point.Latitude, &point.Longitude, &point.Elevation, &point.DistanceMeters); err != nil {
			return nil, err
		}

		result = append(result, point)
	}

	if len(result) > recording.MaxSamples {
		return nil, segment.ErrInvalid
	}

	return result, rows.Err()
}
