package segmentviews

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	segmentrow "github.com/ericbutera/move/internal/storage/ent/segment"
	"github.com/ericbutera/move/internal/storage/timestamp"
	"github.com/google/uuid"
)

func (repository *Repository) overallEfforts(ctx context.Context, owner uuid.UUID, request models.SegmentEffortsRequest) (result models.SegmentEffortPage, resultErr error) {
	result = models.SegmentEffortPage{Efforts: []segment.Attempt{}, Page: request.Page, PerPage: 25}

	found, err := repository.client.Segment.Query().Where(segmentrow.IDEQ(request.ID)).Exist(ctx)
	if err != nil {
		return result, err
	}

	if !found {
		return result, segment.ErrNotFound
	}

	rows, err := repository.client.QueryContext(ctx, `SELECT e.effort_id,e.activity_id,u.name,e.started_at,e.started_at_ns,e.duration_seconds,s.rank,e.user_pid=$2,
 count(*) OVER() FROM segment_overall_standings s
 JOIN segment_global_efforts e USING(effort_id) JOIN users u ON u.pid=s.user_pid
 WHERE s.segment_id=$1 ORDER BY s.rank,e.started_at,e.started_at_ns,e.effort_id`, request.ID, owner)
	if err != nil {
		return result, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		value := segment.Attempt{Points: []segment.EffortPoint{}}

		var remainder int
		if err := rows.Scan(&value.ID, &value.ActivityID, &value.AthleteName, &value.StartedAt, &remainder, &value.DurationSeconds, &value.OverallRank, &value.IsOwner, &result.Total); err != nil {
			return result, err
		}

		value.StartedAt = timestamp.RestoreTime(value.StartedAt, remainder)
		if !value.IsOwner {
			value.ActivityID = uuid.Nil
		}

		if request.Page == 1 {
			result.Efforts = append(result.Efforts, value)
		}
	}

	return result, rows.Err()
}
