package segmentviews

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/timestamp"
	"github.com/google/uuid"
)

// Date filters describe the effort's exact start, including sub-microsecond source time.
func effortFilter(owner uuid.UUID, request models.SegmentEffortsRequest) (string, []any, error) {
	filters := []string{" WHERE e.segment_id=$1 AND e.user_pid=$2"}
	args := []any{request.ID, owner}

	for _, bound := range []struct{ text, operator string }{{request.From, ">="}, {request.To, "<"}} {
		if bound.text == "" {
			continue
		}

		instant, err := time.Parse(time.RFC3339Nano, bound.text)
		if err != nil {
			return "", nil, segment.ErrInvalid
		}

		filters = append(filters, fmt.Sprintf(" AND (e.started_at,e.started_at_ns) %s ($%d::timestamptz,$%d::int)",
			bound.operator, len(args)+1, len(args)+2))
		args = append(args, timestamp.Microseconds(&instant), timestamp.Nanoseconds(&instant))
	}

	return strings.Join(filters, ""), args, nil
}

func (repository *Repository) effortCount(ctx context.Context, sort, filter string, args []any,
) (result int, resultErr error) {
	table := "segment_efforts"

	switch sort {
	case "fastest":
		table = "segment_standings"
	case "awards":
		table = "segment_awards"
	}

	rows, err := repository.client.QueryContext(ctx, "SELECT count(*) FROM "+table+" e"+filter, args...)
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

func scanAttempt(row interface{ Scan(...any) error }) (segment.Attempt, error) {
	value := segment.Attempt{Points: []segment.EffortPoint{}}

	var remainder int

	err := row.Scan(&value.ID, &value.ActivityID, &value.Title, &value.StartedAt, &remainder,
		&value.DurationSeconds, &value.DistanceM, &value.AscentM, &value.AverageGradePercent,
		&value.Rank, &value.Award, &value.EarnedPersonalRank)
	value.StartedAt = timestamp.RestoreTime(value.StartedAt, remainder)

	return value, err
}
