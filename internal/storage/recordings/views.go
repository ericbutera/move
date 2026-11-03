package recordings

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
)

// SaveViews publishes a complete bounded chart in one transaction. Repeated stages
// replace the same version atomically; no public read derives or repairs views.
func (repository *Repository) SaveViews(ctx context.Context, source activity.Import, id string) error {
	_, reference, err := repository.Summary(ctx, source, id)
	if err != nil {
		return err
	}

	value, decisions, err := repository.DerivedInput(ctx, source.UserID, reference.RecordingID)
	if err != nil {
		return err
	}

	points, err := recording.DisplayPoints(value, decisions)
	if err != nil {
		return err
	}

	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := lockRecording(ctx, tx.Client(), reference.RecordingID); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	if _, err := tx.ExecContext(ctx, `INSERT INTO recording_views(recording_id,version) VALUES($1,$2)
 ON CONFLICT(recording_id) DO UPDATE SET version=EXCLUDED.version`, reference.RecordingID,
		recording.ViewVersion); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	if _, err := tx.ExecContext(ctx, "DELETE FROM activity_chart_points WHERE recording_id=$1",
		reference.RecordingID); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	columns := []string{
		"recording_id", "point_no", "sample_no", "elapsed_seconds", "distance_m", "elevation_m",
		"speed_mps", "heart_rate_bpm", "cadence_rpm", "power_w", "break_before", "progress_part", "estimated",
	}

	rows := make([][]any, 0, len(points))
	for index, point := range points {
		rows = append(rows, []any{
			reference.RecordingID, index, point.SampleNo, point.ElapsedSeconds, point.DistanceM,
			point.ElevationM, point.SpeedMPS, point.HeartRateBPM, point.CadenceRPM, point.PowerW, point.Break,
			point.ProgressPart, point.Estimated,
		})
	}

	for offset := 0; offset < len(rows); offset += batchSize {
		if err := insertRows(ctx, tx.Client(), "activity_chart_points", columns,
			rows[offset:min(offset+batchSize, len(rows))]); err != nil {
			return errors.Join(err, tx.Rollback())
		}
	}

	return tx.Commit()
}
