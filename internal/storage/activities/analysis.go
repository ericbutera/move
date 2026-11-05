package activities

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

// Analysis reads saved projections in one read-only snapshot. Replacement or
// definition deletion cannot mix a count with a different effort page.
func (repository *Repository) Analysis(ctx context.Context, owner uuid.UUID,
	request models.AnalysisRequest, recordingID uuid.UUID,
) (models.ActivityAnalysis, error) {
	tx, err := repository.client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return models.ActivityAnalysis{}, err
	}

	result, err := readAnalysis(ctx, tx.Client(), owner, request, recordingID)
	if err != nil {
		return models.ActivityAnalysis{}, errors.Join(err, tx.Rollback())
	}

	if err := tx.Commit(); err != nil {
		return models.ActivityAnalysis{}, err
	}

	return result, nil
}

func readAnalysis(ctx context.Context, client *ent.Client, owner uuid.UUID,
	request models.AnalysisRequest, recordingID uuid.UUID,
) (models.ActivityAnalysis, error) {
	result := models.EmptyActivityAnalysis(recordingID)

	found, err := readAnalysisSelection(ctx, client, owner, request, &result)
	if err != nil {
		return result, err
	}

	if !found {
		return result, activity.ErrNotFound
	}

	if err := readFailures(ctx, client, request.ID, &result); err != nil {
		return result, err
	}

	if err := readChart(ctx, client, &result); err != nil {
		return result, err
	}

	if err := readAnalysisCounts(ctx, client, &result); err != nil {
		return result, err
	}

	if err := readEfforts(ctx, client, request, &result); err != nil {
		return result, err
	}

	if err := readHeartRateZones(ctx, client, &result); err != nil {
		return result, err
	}

	if err := readClimbs(ctx, client, request, &result); err != nil {
		return result, err
	}

	if err := readAnalysisSessions(ctx, client, request, &result); err != nil {
		return result, err
	}

	if err := readAnalysisLaps(ctx, client, request, &result); err != nil {
		return result, err
	}

	return result, nil
}

func readChart(ctx context.Context, client *ent.Client, result *models.ActivityAnalysis) (resultErr error) {
	ready, err := chartReady(ctx, client, result.RecordingID)
	if err != nil {
		return err
	}

	result.Status.Signals = models.SavedAnalysisStatus(ready, false, result.ViewsError)

	if !ready {
		return nil
	}

	rows, err := client.QueryContext(ctx, `SELECT sample_no,elapsed_seconds,distance_m,elevation_m,speed_mps,
 heart_rate_bpm,cadence_rpm,power_w,break_before,progress_part,estimated FROM activity_chart_points
 WHERE recording_id=$1 ORDER BY point_no LIMIT $2`, result.RecordingID, recording.MaxChartPoints)
	if err != nil {
		return err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		var point models.ActivityChartPoint
		if err := rows.Scan(&point.SampleNo, &point.ElapsedSeconds, &point.DistanceM, &point.ElevationM, &point.SpeedMPS,
			&point.HeartRateBPM, &point.CadenceRPM, &point.PowerW, &point.Break,
			&point.ProgressPart, &point.Estimated); err != nil {
			return err
		}

		result.ChartPoints = append(result.ChartPoints, point)
	}

	result.Status.Signals = models.SavedAnalysisStatus(true, len(result.ChartPoints) > 0, nil)

	return rows.Err()
}

func readAnalysisSelection(ctx context.Context, client *ent.Client, owner uuid.UUID,
	request models.AnalysisRequest, result *models.ActivityAnalysis,
) (found bool, resultErr error) {
	rows, err := client.QueryContext(ctx, `SELECT a.recording_sha256 FROM activities a
 JOIN recordings r ON r.id=a.recording_id AND r.sha256=a.recording_sha256
 WHERE a.id=$1 AND a.user_pid=$2 AND a.recording_id=$3 AND a.deleted_at IS NULL`,
		request.ID, owner, result.RecordingID)
	if err != nil {
		return false, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if !rows.Next() {
		return false, rows.Err()
	}

	if err := rows.Scan(&result.RecordingSHA256); err != nil {
		return false, err
	}

	return true, rows.Err()
}

func chartReady(ctx context.Context, client *ent.Client, id uuid.UUID) (ready bool, resultErr error) {
	rows, err := client.QueryContext(ctx, "SELECT recording_id FROM recording_views WHERE recording_id=$1", id)
	if err != nil {
		return false, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	return rows.Next(), rows.Err()
}
