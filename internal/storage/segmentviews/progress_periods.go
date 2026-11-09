package segmentviews

import (
	"context"
	"errors"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/timestamp"
	"github.com/google/uuid"
)

const progressPeriodsFrom = ` FROM segment_period_bests p
 JOIN activities a ON a.id=p.activity_id AND a.recording_id=p.recording_id AND a.deleted_at IS NULL
 JOIN recordings r ON r.id=p.recording_id AND r.sha256=a.recording_sha256
 WHERE p.segment_id=$1 AND p.user_pid=$2 AND p.grain=$3 AND p.period_start >= $4 AND p.period_start < $5`

func (repository *Repository) progressPeriods(ctx context.Context, owner uuid.UUID, request models.SegmentProgressRequest, result models.SegmentProgressPage) (_ models.SegmentProgressPage, resultErr error) {
	window := request.Window()
	args := make([]any, 0, 6)
	args = append(args, request.ID, owner, window.Grain, window.From, window.To)

	total, err := repository.progressCount(ctx, progressPeriodsFrom, args)
	if err != nil {
		return result, err
	}

	result.Total = total

	args = append(args, (request.Page-1)*yearlyPageSize)

	rows, err := repository.client.QueryContext(ctx, `SELECT p.period_start,p.effort_id,p.activity_id,
 COALESCE(a.edited_title,r.title),p.started_at,p.started_at_ns,p.duration_seconds,
 p.improvement_previous_seconds,p.improvement_first_seconds,p.percentile`+progressPeriodsFrom+
		` ORDER BY p.period_start DESC LIMIT 25 OFFSET $6`, args...)
	if err != nil {
		return result, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		var (
			point     models.SegmentProgressPoint
			period    time.Time
			remainder int
		)
		if err := rows.Scan(&period, &point.EffortID, &point.ActivityID, &point.Title, &point.StartedAt,
			&remainder, &point.DurationSeconds, &point.ImprovementPreviousSeconds, &point.ImprovementFirstSeconds, &point.Percentile); err != nil {
			return result, err
		}

		point.Period = period.UTC().Format(time.DateOnly)
		point.StartedAt = *timestamp.RestoreTime(&point.StartedAt, remainder)
		result.Points = append(result.Points, point)
	}

	return result, rows.Err()
}

func (repository *Repository) progressCount(ctx context.Context, from string, args []any) (_ int, resultErr error) {
	rows, err := repository.client.QueryContext(ctx, "SELECT count(*)"+from, args...)
	if err != nil {
		return 0, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	var total int
	if rows.Next() {
		if err := rows.Scan(&total); err != nil {
			return 0, err
		}
	}

	return total, rows.Err()
}
