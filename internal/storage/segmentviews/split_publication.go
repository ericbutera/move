package segmentviews

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/timestamp"
	"github.com/google/uuid"
)

func (repository *Repository) CreateSplitBests(ctx context.Context, owner, id uuid.UUID) error {
	return repository.replace(ctx, owner, id, func(client *ent.Client) error {
		inputs, err := readSplitAttempts(ctx, client, owner, id)
		if err != nil {
			return err
		}

		if _, err := client.ExecContext(ctx, "DELETE FROM segment_split_bests WHERE segment_id=$1 AND user_pid=$2", id, owner); err != nil {
			return err
		}

		for _, count := range segment.SupportedSplitCounts() {
			result := segment.BestSplits(inputs[count], count)
			if err := writeSplitPublication(ctx, client, owner, id, result); err != nil {
				return err
			}
		}

		return nil
	})
}

func readSplitAttempts(ctx context.Context, client *ent.Client, owner, id uuid.UUID) (result map[int][]segment.SplitAttempt, resultErr error) {
	rows, err := client.QueryContext(ctx, `SELECT e.effort_id,e.split_count,e.activity_id,e.recording_id,e.started_at,e.started_at_ns,e.duration_seconds,
 s.section_no,s.seconds,s.distance_m,s.average_speed_mps
 FROM segment_split_efforts e JOIN segment_effort_splits s USING(effort_id,split_count)
 WHERE e.segment_id=$1 AND e.user_pid=$2 ORDER BY e.split_count,e.effort_id,s.section_no`, id, owner)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = make(map[int][]segment.SplitAttempt)

	for rows.Next() {
		var (
			attempt   segment.SplitAttempt
			split     segment.EffortSplit
			remainder int
		)

		if err := rows.Scan(&attempt.ID, &attempt.Count, &attempt.ActivityID, &attempt.RecordingID, &attempt.StartedAt, &remainder,
			&attempt.DurationSeconds, &split.Section, &split.Seconds, &split.DistanceMeters, &split.AverageSpeed); err != nil {
			return nil, err
		}

		attempt.StartedAt = timestamp.RestoreTime(attempt.StartedAt, remainder)
		split.Count = attempt.Count

		group := result[attempt.Count]
		if len(group) == 0 || group[len(group)-1].ID != attempt.ID {
			group = append(group, attempt)
		}

		group[len(group)-1].Splits = append(group[len(group)-1].Splits, split)
		result[attempt.Count] = group
	}

	return result, rows.Err()
}
