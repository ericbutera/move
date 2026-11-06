package segmentviews

import (
	"context"
	"errors"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/ericbutera/move/internal/storage/segmentstate"
	"github.com/ericbutera/move/internal/storage/timestamp"
	"github.com/google/uuid"
)

type effortWindow struct {
	segment.Effort

	ID        uuid.UUID
	SegmentID uuid.UUID
}

// CreateEffortViews saves typed points atomically from the selected native recording
// and its saved normalization decisions. A retry replaces only these effort views.
func (repository *Repository) CreateEffortViews(ctx context.Context, reference activity.Reference, id uuid.UUID) error {
	return repository.createViews(ctx, reference, &id)
}

// CreateActivityEffortViews loads the selected recording once for all of its matched definitions.
// Matching and view publication remain separate, independently retryable stages.
func (repository *Repository) CreateActivityEffortViews(ctx context.Context, reference activity.Reference) error {
	return repository.createViews(ctx, reference, nil)
}

func (repository *Repository) createViews(ctx context.Context, reference activity.Reference, id *uuid.UUID) error {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := createEffortViews(ctx, tx.Client(), reference, id); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

func createEffortViews(ctx context.Context, client *ent.Client, reference activity.Reference, id *uuid.UUID) error {
	// Use the matching stage's recording lock order; never lock other activities or definitions.
	if err := recordings.LockOutputs(ctx, client, reference.RecordingID); err != nil {
		return err
	}

	efforts, err := currentEffortWindows(ctx, client, reference, id)
	if err != nil || len(efforts) == 0 {
		return err
	}

	value, decisions, err := recordings.New(client).DerivedInput(ctx, reference.UserID, reference.RecordingID)
	if err != nil {
		return err
	}

	for _, effort := range efforts {
		analysis, err := segment.AnalyzeEffort(value.Samples, decisions, effort.Effort)
		if err != nil {
			return err
		}

		if err := saveEffortPoints(ctx, client, reference.RecordingID, effort.ID, analysis.Points); err != nil {
			return err
		}

		if err := saveEffortSplits(ctx, client, reference, effort, analysis.Splits); err != nil {
			return err
		}
	}

	return segmentstate.InvalidateRecording(ctx, client, reference)
}

func currentEffortWindows(ctx context.Context, client *ent.Client, reference activity.Reference,
	id *uuid.UUID,
) (result []effortWindow, resultErr error) {
	query := `SELECT e.id,e.segment_id,e.first_sample,e.last_sample,e.distance_m,e.duration_seconds,e.started_at,e.started_at_ns
 FROM segment_efforts e JOIN activities a ON a.recording_id=e.recording_id
 AND a.id=$1 AND a.user_pid=$2 AND a.recording_sha256=$3 AND a.deleted_at IS NULL
 WHERE e.recording_id=$4
 AND NOT EXISTS(SELECT 1 FROM segment_effort_views v WHERE v.effort_id=e.id)`
	arguments := []any{reference.ID, reference.UserID, reference.SHA256, reference.RecordingID}

	if id != nil {
		query += " AND e.segment_id=$5"

		arguments = append(arguments, *id)
	}

	rows, err := client.QueryContext(ctx, query+" ORDER BY e.first_sample,e.id FOR SHARE OF a,e", arguments...)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		var (
			effort    effortWindow
			remainder int
		)

		if err := rows.Scan(&effort.ID, &effort.SegmentID, &effort.FirstSample, &effort.LastSample,
			&effort.DistanceMeters, &effort.DurationSeconds, &effort.StartedAt, &remainder); err != nil {
			return nil, err
		}

		effort.StartedAt = timestamp.RestoreTime(effort.StartedAt, remainder)
		result = append(result, effort)
	}

	return result, rows.Err()
}

func saveEffortPoints(ctx context.Context, client *ent.Client, recordingID, id uuid.UUID,
	points []segment.EffortPoint,
) error {
	if _, err := client.ExecContext(ctx, "DELETE FROM segment_effort_views WHERE effort_id=$1", id); err != nil {
		return err
	}

	if _, err := client.ExecContext(ctx,
		"INSERT INTO segment_effort_views(effort_id,recording_id,point_count) VALUES($1,$2,$3)",
		id, recordingID, len(points)); err != nil {
		return err
	}

	if len(points) == 0 {
		return nil
	}

	// The domain bound keeps this single batched insert below PostgreSQL's parameter limit.
	insert := sql.Dialect(dialect.Postgres).Insert("segment_effort_points").Columns(
		"effort_id", "point_no", "sample_no", "progress", "elapsed_seconds", "latitude", "longitude",
		"elevation_m", "heart_rate_bpm", "cadence_rpm", "power_w", "speed_mps", "break_before")
	for index, point := range points {
		insert.Values(id, index, point.SampleNo, point.Progress, point.ElapsedSeconds, point.Latitude, point.Longitude,
			point.ElevationM, point.HeartRateBPM, point.CadenceRPM, point.PowerW, point.SpeedMPS, point.Break)
	}

	query, arguments := insert.Query()
	_, err := client.ExecContext(ctx, query, arguments...)

	return err
}
