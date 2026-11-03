package segments

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/segment"
	row "github.com/ericbutera/move/internal/storage/ent/segment"
	"github.com/google/uuid"
)

func (repository *Repository) definitions(ctx context.Context, owner, after uuid.UUID) ([]segment.Definition, error) {
	rows, err := repository.client.Segment.Query().Where(row.UserPidEQ(owner), row.IDGT(after)).
		Order(row.ByID()).Limit(25).All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]segment.Definition, 0, len(rows))
	for _, saved := range rows {
		points, err := repository.points(ctx, saved.ID)
		if err != nil {
			return nil, err
		}

		result = append(result, segment.Definition{SavedSegment: summary(saved), Points: points})
	}

	return result, nil
}

func (repository *Repository) points(ctx context.Context, id uuid.UUID,
) (result []segment.Point, resultErr error) {
	rows, err := repository.client.QueryContext(ctx, `SELECT latitude,longitude,elevation_m
 FROM segment_points WHERE segment_id=$1 ORDER BY point_no LIMIT $2`, id, recording.MaxSamples+1)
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

	if len(result) > recording.MaxSamples {
		return nil, segment.ErrInvalid
	}

	return result, rows.Err()
}
