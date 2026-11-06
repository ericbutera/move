package segmentviews

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

const attemptsFrom = ` FROM segment_efforts e
 JOIN activities a ON a.id=e.activity_id AND a.recording_id=e.recording_id AND a.deleted_at IS NULL
 JOIN recordings r ON r.id=e.recording_id AND r.sha256=a.recording_sha256
 LEFT JOIN segment_standings s ON s.effort_id=e.id
 LEFT JOIN segment_awards w ON w.effort_id=e.id`

const attemptColumns = `e.id,e.activity_id,COALESCE(a.edited_title,r.title),e.started_at,e.started_at_ns,
 e.duration_seconds,e.distance_m,e.ascent_m,e.average_grade_percent,s.rank,w.kind,w.personal_rank`

func (repository *Repository) Efforts(ctx context.Context, owner uuid.UUID,
	request models.SegmentEffortsRequest,
) (models.SegmentEffortPage, error) {
	tx, err := repository.client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return models.SegmentEffortPage{}, err
	}

	result, err := (&Repository{client: tx.Client()}).efforts(ctx, owner, request)
	if err != nil {
		return result, errors.Join(err, tx.Rollback())
	}

	return result, tx.Commit()
}

func (repository *Repository) efforts(ctx context.Context, owner uuid.UUID,
	request models.SegmentEffortsRequest,
) (result models.SegmentEffortPage, resultErr error) {
	result = models.SegmentEffortPage{Efforts: []segment.Attempt{}, Page: request.Page, PerPage: 25}
	if err := repository.authorize(ctx, owner, request.ID); err != nil {
		return result, err
	}

	filters, args, err := effortFilter(owner, request)
	if err != nil {
		return result, err
	}

	total, err := repository.effortCount(ctx, request.Sort, filters, args)
	if err != nil {
		return result, err
	}

	result.Total = total
	order := "e.started_at DESC NULLS LAST,e.started_at_ns DESC,e.id"

	switch request.Sort {
	case "fastest":
		filters += " AND s.rank IS NOT NULL"
		order = "s.rank,e.started_at,e.started_at_ns,e.id"
	case "awards":
		filters += " AND w.kind IS NOT NULL"
	}

	query := "SELECT " + attemptColumns + attemptsFrom + filters + " ORDER BY " + order +
		fmt.Sprintf(" LIMIT 25 OFFSET $%d", len(args)+1)
	args = append(args, (request.Page-1)*25)

	rows, err := repository.client.QueryContext(ctx, query, args...)
	if err != nil {
		return result, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		value, err := scanAttempt(rows)
		if err != nil {
			return result, err
		}

		result.Efforts = append(result.Efforts, value)
	}

	return result, rows.Err()
}
