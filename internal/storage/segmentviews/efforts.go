package segmentviews

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

const attemptsFrom = ` FROM segment_efforts e
 JOIN activities a ON a.recording_id=e.recording_id AND a.deleted_at IS NULL
 JOIN recordings r ON r.id=e.recording_id
 LEFT JOIN segment_standings s ON s.effort_id=e.id
 LEFT JOIN segment_awards w ON w.effort_id=e.id
 WHERE e.segment_id=$1 AND a.user_pid=$2`

const attemptColumns = `e.id,a.id,COALESCE(a.edited_title,r.title),a.started_at,
 e.duration_seconds,e.distance_m,e.ascent_m,e.average_grade_percent,s.rank,w.kind`

func (repository *Repository) Efforts(ctx context.Context, owner uuid.UUID,
	request models.SegmentEffortsRequest,
) (result models.SegmentEffortPage, resultErr error) {
	result = models.SegmentEffortPage{Efforts: []segment.Attempt{}, Page: request.Page, PerPage: 25}
	if err := repository.authorize(ctx, owner, request.ID); err != nil {
		return result, err
	}

	filters := ` AND (NULLIF($3,'')::timestamptz IS NULL OR a.started_at >= NULLIF($3,'')::timestamptz)
 AND (NULLIF($4,'')::timestamptz IS NULL OR a.started_at < NULLIF($4,'')::timestamptz)`
	order := "a.started_at DESC NULLS LAST,e.first_sample,e.id"

	if request.Sort == "fastest" {
		filters += " AND s.rank IS NOT NULL"
		order = "s.rank,a.started_at,e.id"
	}

	if request.Sort == "awards" {
		filters += " AND w.kind IS NOT NULL"
	}

	total, err := repository.effortCount(ctx, owner, request, filters)
	if err != nil {
		return result, err
	}

	result.Total = total

	rows, err := repository.client.QueryContext(ctx, "SELECT "+attemptColumns+
		attemptsFrom+filters+" ORDER BY "+order+" LIMIT 25 OFFSET $5", request.ID, owner,
		request.From, request.To, (request.Page-1)*25)
	if err != nil {
		return result, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		value := segment.Attempt{Points: []segment.EffortPoint{}}
		if err := rows.Scan(&value.ID, &value.ActivityID, &value.Title, &value.StartedAt,
			&value.DurationSeconds, &value.DistanceM, &value.AscentM, &value.AverageGradePercent,
			&value.Rank, &value.Award); err != nil {
			return result, err
		}

		result.Efforts = append(result.Efforts, value)
	}

	return result, rows.Err()
}

func (repository *Repository) effortCount(ctx context.Context, owner uuid.UUID,
	request models.SegmentEffortsRequest, filters string,
) (result int, resultErr error) {
	rows, err := repository.client.QueryContext(ctx, "SELECT count(*)"+attemptsFrom+filters,
		request.ID, owner, request.From, request.To)
	if err != nil {
		return 0, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if rows.Next() {
		if err := rows.Scan(&result); err != nil {
			return 0, err
		}
	}

	return result, rows.Err()
}
