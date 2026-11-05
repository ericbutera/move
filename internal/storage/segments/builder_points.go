package segments

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/timestamp"
	"github.com/google/uuid"
)

type builderPart struct{ number, first, last, count int }

func (repository *Repository) builderPart(ctx context.Context, id uuid.UUID, page int) (result builderPart, resultErr error) {
	rows, err := repository.client.QueryContext(ctx, "SELECT part_no,first_sample,last_sample,sample_count FROM route_parts WHERE recording_id=$1 ORDER BY part_no LIMIT 1 OFFSET $2", id, page-1)
	if err != nil {
		return result, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if !rows.Next() {
		return result, errors.Join(segment.ErrInvalid, rows.Err())
	}

	if err := rows.Scan(&result.number, &result.first, &result.last, &result.count); err != nil {
		return result, err
	}

	return result, rows.Err()
}

// Builder reads expose saved accepted points for explicit editing, never a reduced display.
func (repository *Repository) builderPoints(ctx context.Context, id uuid.UUID, part builderPart) (result []segment.BuilderPoint, resultErr error) {
	rows, err := repository.client.QueryContext(ctx, `SELECT sample_no,ST_Y(position),ST_X(position),elevation_m,progress_m,progress_part_no,progress_estimated,recorded_at,recorded_at_ns
 FROM activity_samples WHERE recording_id=$1 AND part_no=$2 AND sample_no BETWEEN $3 AND $4
 AND position IS NOT NULL AND gps_accepted ORDER BY sample_no LIMIT $5`, id, part.number, part.first, part.last, activity.MaxRouteDisplayPoints+1)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = []segment.BuilderPoint{}

	for rows.Next() {
		var (
			point segment.BuilderPoint
			ns    int
		)
		if err := rows.Scan(&point.SampleNo, &point.Latitude, &point.Longitude, &point.Elevation, &point.Distance, &point.ProgressPart, &point.DistanceEstimated, &point.RecordedAt, &ns); err != nil {
			return nil, err
		}

		point.RecordedAt = timestamp.RestoreTime(point.RecordedAt, ns)
		result = append(result, point)
	}

	if len(result) > activity.MaxRouteDisplayPoints {
		return nil, segment.ErrBuilderSize
	}

	return result, rows.Err()
}
