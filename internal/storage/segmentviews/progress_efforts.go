package segmentviews

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/timestamp"
	"github.com/google/uuid"
)

func (repository *Repository) progressEfforts(ctx context.Context, owner uuid.UUID, request models.SegmentProgressRequest, result models.SegmentProgressPage) (_ models.SegmentProgressPage, resultErr error) {
	window := request.Window()

	filters, args, err := effortFilter(owner, models.SegmentEffortsRequest{
		ID:   request.ID,
		From: window.From.Format(time.RFC3339), To: window.To.Format(time.RFC3339),
	})
	if err != nil {
		return result, err
	}

	from := attemptsFrom + ` LEFT JOIN segment_period_bests d ON d.grain='day' AND d.segment_id=e.segment_id AND d.user_pid=e.user_pid
 AND d.period_start=date_trunc('day',e.started_at,'UTC')` + filters + " AND e.duration_seconds IS NOT NULL"

	total, err := repository.progressCount(ctx, from, args)
	if err != nil {
		return result, err
	}

	result.Total = total

	args = append(args, (request.Page-1)*yearlyPageSize)

	rows, err := repository.client.QueryContext(ctx, `SELECT e.id,e.activity_id,COALESCE(a.edited_title,r.title),e.started_at,e.started_at_ns,
 e.duration_seconds,s.percentile,d.duration_seconds,d.percentile`+from+
		" ORDER BY e.started_at DESC,e.started_at_ns DESC,e.id DESC LIMIT 25 OFFSET $7", args...)
	if err != nil {
		return result, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		point, err := scanProgressEffort(rows)
		if err != nil {
			return result, err
		}

		result.Points = append(result.Points, point)
	}

	return result, rows.Err()
}

func scanProgressEffort(rows *sql.Rows) (models.SegmentProgressPoint, error) {
	var (
		point     models.SegmentProgressPoint
		remainder int
	)
	if err := rows.Scan(&point.EffortID, &point.ActivityID, &point.Title, &point.StartedAt,
		&remainder, &point.DurationSeconds, &point.Percentile, &point.DailyBestSeconds, &point.DailyBestPercentile); err != nil {
		return point, err
	}

	point.StartedAt = *timestamp.RestoreTime(&point.StartedAt, remainder)
	point.Period = point.StartedAt.UTC().Format(time.DateOnly)

	return point, nil
}
