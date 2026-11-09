package segmentviews

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/timestamp"
	"github.com/google/uuid"
)

const yearlyPageSize = 25

func (repository *Repository) YearlyBests(ctx context.Context, owner uuid.UUID, request models.SegmentYearlyRequest) (models.SegmentYearlyPage, error) {
	tx, err := repository.client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return models.SegmentYearlyPage{}, err
	}

	result, err := (&Repository{client: tx.Client()}).yearlyBests(ctx, owner, request)
	if err != nil {
		return result, errors.Join(err, tx.Rollback())
	}

	return result, tx.Commit()
}

func (repository *Repository) yearlyBests(ctx context.Context, owner uuid.UUID, request models.SegmentYearlyRequest) (result models.SegmentYearlyPage, resultErr error) {
	result = models.SegmentYearlyPage{Years: []segment.YearlyBest{}, Page: request.Page, PerPage: yearlyPageSize}
	if err := repository.yearlyHeader(ctx, owner, request.ID, &result); err != nil {
		return result, err
	}

	rows, err := repository.client.QueryContext(ctx, `SELECT y.year,y.effort_id,y.activity_id,
 COALESCE(a.edited_title,r.title),y.started_at,y.started_at_ns,y.duration_seconds,
 y.improvement_previous_seconds,y.improvement_first_seconds,y.percentile
 FROM segment_yearly_bests y
 JOIN activities a ON a.id=y.activity_id
 JOIN recordings r ON r.id=y.recording_id
 WHERE y.segment_id=$1 AND y.user_pid=$2 ORDER BY y.year DESC LIMIT $3 OFFSET $4`,
		request.ID, owner, yearlyPageSize, (request.Page-1)*yearlyPageSize)
	if err != nil {
		return result, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		var (
			best      segment.YearlyBest
			remainder int
		)

		if err := rows.Scan(&best.Year, &best.EffortID, &best.ActivityID, &best.Title,
			&best.StartedAt, &remainder, &best.DurationSeconds, &best.ImprovementPreviousSeconds, &best.ImprovementFirstSeconds, &best.Percentile); err != nil {
			return result, err
		}

		best.StartedAt = *timestamp.RestoreTime(&best.StartedAt, remainder)
		result.Years = append(result.Years, best)
	}

	return result, rows.Err()
}

func (repository *Repository) yearlyHeader(ctx context.Context, owner, id uuid.UUID, result *models.SegmentYearlyPage) (resultErr error) {
	rows, err := repository.client.QueryContext(ctx, `SELECT p.calculated_at,
 (SELECT count(*) FROM segment_yearly_bests y WHERE y.segment_id=s.id AND y.user_pid=$2)
 FROM segments s LEFT JOIN segment_summaries p ON p.segment_id=s.id AND p.user_pid=$2
 WHERE s.id=$1 AND s.user_pid=$2`, id, owner)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if !rows.Next() {
		return errors.Join(segment.ErrNotFound, rows.Err())
	}

	return rows.Scan(&result.CalculatedAt, &result.Total)
}
