package activities

import (
	"context"
	"errors"
	"strconv"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
)

func readEfforts(ctx context.Context, client *ent.Client, request models.AnalysisRequest,
	result *models.ActivityAnalysis,
) (resultErr error) {
	rows, err := client.QueryContext(ctx, `SELECT e.id,e.segment_id,s.title,e.duration_seconds,e.distance_m,
 e.first_sample,e.last_sample,e.ascent_m,e.average_grade_percent,st.rank,v.effort_id IS NOT NULL,
 EXISTS(SELECT 1 FROM segment_effort_points p WHERE p.effort_id=e.id)
 FROM segment_efforts e JOIN segments s ON s.id=e.segment_id
 LEFT JOIN segment_effort_views v ON v.effort_id=e.id
LEFT JOIN segment_standings st ON st.effort_id=e.id
 WHERE e.recording_id=$1 ORDER BY e.first_sample,e.last_sample,e.id LIMIT $2 OFFSET $3`,
		result.RecordingID, models.AnalysisPageSize, (request.EffortPage-1)*models.AnalysisPageSize)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		var effort models.ActivitySegmentEffort

		var complete, populated bool
		if err := rows.Scan(&effort.ID, &effort.SegmentID, &effort.Title, &effort.DurationSeconds, &effort.DistanceM,
			&effort.FirstSample, &effort.LastSample, &effort.AscentM, &effort.AverageGradePercent,
			&effort.PersonalRank, &complete, &populated); err != nil {
			return err
		}

		effort.PlaybackStatus = models.SavedAnalysisStatus(complete, populated, result.MatchingError)
		result.SegmentEfforts = append(result.SegmentEfforts, effort)
	}

	return rows.Err()
}

func readAnalysisLaps(ctx context.Context, client *ent.Client, request models.AnalysisRequest,
	result *models.ActivityAnalysis,
) (resultErr error) {
	rows, err := client.QueryContext(ctx, `SELECT lap_no,elapsed_seconds,distance_m,average_speed_mps,
 average_heart_rate_bpm,max_heart_rate_bpm,timer_seconds,energy_j,max_speed_mps,
 average_cadence_rpm,max_cadence_rpm,average_power_w,max_power_w
 FROM recording_laps WHERE recording_id=$1 ORDER BY lap_no LIMIT $2 OFFSET $3`, result.RecordingID,
		models.AnalysisPageSize, (request.LapPage-1)*models.AnalysisPageSize)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		var lap models.ActivityLap
		if err := rows.Scan(&lap.LapIndex, &lap.DurationSeconds, &lap.DistanceM, &lap.AverageSpeedMPS,
			&lap.AverageHeartRateBPM, &lap.MaxHeartRateBPM, &lap.TimerSeconds, &lap.EnergyJ, &lap.MaxSpeedMPS,
			&lap.AverageCadenceRPM, &lap.MaxCadenceRPM, &lap.AveragePowerW, &lap.MaxPowerW); err != nil {
			return err
		}

		lap.Title = "Lap " + strconv.Itoa(lap.LapIndex+1)
		result.Laps = append(result.Laps, lap)
	}

	return rows.Err()
}

func readAnalysisCounts(ctx context.Context, client *ent.Client, result *models.ActivityAnalysis) (resultErr error) {
	rows, err := client.QueryContext(ctx, `SELECT
 (SELECT count(*) FROM segment_efforts WHERE recording_id=$1),
 (SELECT count(*) FROM recording_laps WHERE recording_id=$1),
 NOT EXISTS(SELECT 1 FROM segments s
 WHERE s.user_pid=(SELECT user_pid FROM recordings WHERE id=$1)
 AND NOT EXISTS(SELECT 1 FROM segment_match_results m
 WHERE m.recording_id=$1 AND m.segment_id=s.id)),
 NOT EXISTS(SELECT 1 FROM segment_efforts e LEFT JOIN segment_effort_views v ON v.effort_id=e.id
 WHERE e.recording_id=$1 AND v.effort_id IS NULL),
 EXISTS(SELECT 1 FROM segment_efforts e JOIN segment_effort_points p ON p.effort_id=e.id
 WHERE e.recording_id=$1)
 `, result.RecordingID)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if rows.Next() {
		var matched, projected, populated bool
		if err := rows.Scan(&result.SegmentEffortCount, &result.LapCount, &matched, &projected, &populated); err != nil {
			return err
		}

		result.Status.Segments = models.SavedAnalysisStatus(matched, result.SegmentEffortCount > 0, result.MatchingError)
		result.Status.EffortViews = models.SavedAnalysisStatus(matched && projected, populated, result.MatchingError)
		result.Status.Laps = models.SavedAnalysisStatus(true, result.LapCount > 0, nil)
	}

	return rows.Err()
}
