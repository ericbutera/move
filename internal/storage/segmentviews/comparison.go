package segmentviews

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

// Comparison reads headers and points from one snapshot without locking activity rows.
func (repository *Repository) Comparison(ctx context.Context, owner uuid.UUID,
	request models.SegmentComparisonRequest,
) (models.SegmentComparison, error) {
	ids, err := request.IDs()
	if err != nil {
		return models.SegmentComparison{}, err
	}

	tx, err := repository.client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return models.SegmentComparison{}, err
	}

	selected := &Repository{client: tx.Client()}

	result, err := selected.comparison(ctx, owner, request, ids)
	if err != nil {
		return result, errors.Join(err, tx.Rollback())
	}

	return result, tx.Commit()
}

func (repository *Repository) comparison(ctx context.Context, owner uuid.UUID,
	request models.SegmentComparisonRequest, ids []uuid.UUID,
) (result models.SegmentComparison, resultErr error) {
	if err := repository.authorize(ctx, request.ID); err != nil {
		return result, err
	}

	rows, err := repository.client.QueryContext(ctx, "SELECT "+attemptColumns+`
 FROM segment_efforts e JOIN segment_effort_views v ON v.effort_id=e.id
 JOIN activities a ON a.id=e.activity_id AND a.recording_id=e.recording_id AND a.deleted_at IS NULL
 JOIN recordings r ON r.id=e.recording_id AND r.sha256=a.recording_sha256
 LEFT JOIN segment_standings s ON s.effort_id=e.id LEFT JOIN segment_awards w ON w.effort_id=e.id
 LEFT JOIN segment_overall_standings g ON g.effort_id=e.id LEFT JOIN segment_overall_awards o ON o.effort_id=e.id
 WHERE e.segment_id=$1 AND e.user_pid=$2 AND e.id=ANY($3)`, request.ID, owner, ids)
	if err != nil {
		return result, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	found := make(map[uuid.UUID]segment.Attempt, len(ids))

	for rows.Next() {
		value, err := scanAttempt(rows)
		if err != nil {
			return result, err
		}

		found[value.ID] = value
	}

	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return result, err
	}

	if len(found) != len(ids) {
		return result, segment.ErrNotFound
	}

	if err := repository.comparisonPoints(ctx, found, ids); err != nil {
		return result, err
	}

	result.Efforts = make([]segment.Attempt, 0, len(ids))
	for _, id := range ids {
		result.Efforts = append(result.Efforts, found[id])
	}

	return result, nil
}

func (repository *Repository) comparisonPoints(ctx context.Context, found map[uuid.UUID]segment.Attempt,
	ids []uuid.UUID,
) (resultErr error) {
	rows, err := repository.client.QueryContext(ctx, `SELECT effort_id,progress,elapsed_seconds,latitude,longitude,
 elevation_m,heart_rate_bpm,power_w,speed_mps,cadence_rpm,sample_no,break_before FROM segment_effort_points
 WHERE effort_id=ANY($1) ORDER BY effort_id,point_no LIMIT 16000`, ids)
	if err != nil {
		return err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		var id uuid.UUID

		var point segment.EffortPoint
		if err := rows.Scan(&id, &point.Progress, &point.ElapsedSeconds, &point.Latitude, &point.Longitude,
			&point.ElevationM, &point.HeartRateBPM, &point.PowerW, &point.SpeedMPS,
			&point.CadenceRPM, &point.SampleNo, &point.Break); err != nil {
			return err
		}

		value := found[id]
		value.Points = append(value.Points, point)
		found[id] = value
	}

	return rows.Err()
}
