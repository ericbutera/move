package segmentviews

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/timestamp"
	"github.com/google/uuid"
)

func (repository *Repository) selectedSplit(ctx context.Context, owner uuid.UUID, request models.SegmentSplitsRequest, result *models.SegmentSplits) (resultErr error) {
	rows, err := repository.client.QueryContext(ctx, `SELECT p.effort_id,p.activity_id,COALESCE(a.edited_title,r.title),
 p.started_at,p.started_at_ns,p.duration_seconds,p.available_seconds,s.section_no,s.seconds,s.available_seconds,s.average_speed_mps
 FROM segment_split_efforts p JOIN segment_effort_splits s USING(effort_id,split_count)
 JOIN activities a ON a.id=p.activity_id JOIN recordings r ON r.id=p.recording_id
 WHERE p.effort_id=$1 AND p.segment_id=$2 AND p.user_pid=$3 AND p.split_count=$4 ORDER BY s.section_no`,
		request.EffortID, request.ID, owner, request.Count)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	count := 0
	ready := true

	for rows.Next() {
		selected, number, section, err := scanSelectedSplit(rows)
		if err != nil {
			return err
		}

		result.Selected = &selected
		result.Sections[number-1].SelectedSeconds = section.SelectedSeconds
		result.Sections[number-1].AvailableSeconds = section.AvailableSeconds
		result.Sections[number-1].SelectedSpeed = section.SelectedSpeed
		ready = ready && selected.AvailableSeconds != nil && section.AvailableSeconds != nil
		count++
	}

	if err := rows.Err(); err != nil {
		return err
	}

	if count == request.Count && ready {
		result.SelectedStatus = models.SplitReady

		return nil
	}

	if count > 0 {
		result.SelectedStatus = models.SplitPending

		return nil
	}

	result.SelectedStatus, err = repository.missingSplitsStatus(ctx, request.EffortID)

	return err
}

func scanSelectedSplit(row interface{ Scan(...any) error }) (segment.SplitEffort, int, models.SegmentSplitSection, error) {
	var (
		selected          segment.SplitEffort
		section           models.SegmentSplitSection
		remainder, number int
	)

	err := row.Scan(&selected.ID, &selected.ActivityID, &selected.Title, &selected.StartedAt, &remainder, &selected.DurationSeconds,
		&selected.AvailableSeconds, &number, &section.SelectedSeconds, &section.AvailableSeconds, &section.SelectedSpeed)
	selected.StartedAt = timestamp.RestoreTime(selected.StartedAt, remainder)

	return selected, number, section, err
}

func (repository *Repository) missingSplitsStatus(ctx context.Context, id uuid.UUID) (status models.SplitStatus, resultErr error) {
	rows, err := repository.client.QueryContext(ctx, "SELECT 1 FROM segment_effort_views WHERE effort_id=$1", id)
	if err != nil {
		return models.SplitPending, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if rows.Next() {
		return models.SplitUnavailable, nil
	}

	return models.SplitPending, rows.Err()
}
