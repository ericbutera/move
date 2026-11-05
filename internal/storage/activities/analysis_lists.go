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
) error {
	input := models.ActivitySegmentRunsRequest{
		ID: request.ID, Page: request.EffortPage, RecordingID: result.RecordingID.String(),
	}
	efforts, err := readEffortPage(ctx, client, input, result.MatchingError)
	result.SegmentEfforts = efforts

	return err
}

func readAnalysisLaps(ctx context.Context, client *ent.Client, request models.AnalysisRequest,
	result *models.ActivityAnalysis,
) (resultErr error) {
	rows, err := client.QueryContext(ctx, `SELECT lap_no,elapsed_seconds,distance_m,average_speed_mps,
 average_heart_rate_bpm,max_heart_rate_bpm,timer_seconds,energy_j,max_speed_mps,
 average_cadence_rpm,max_cadence_rpm,average_power_w,max_power_w,moving_seconds,ascent_m,descent_m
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
			&lap.AverageCadenceRPM, &lap.MaxCadenceRPM, &lap.AveragePowerW, &lap.MaxPowerW,
			&lap.MovingSeconds, &lap.AscentM, &lap.DescentM); err != nil {
			return err
		}

		lap.Title = "Lap " + strconv.Itoa(lap.LapIndex+1)
		result.Laps = append(result.Laps, lap)
	}

	return rows.Err()
}

func readAnalysisCounts(ctx context.Context, client *ent.Client, result *models.ActivityAnalysis) (resultErr error) {
	rows, err := client.QueryContext(ctx, `SELECT COALESCE(s.effort_count,0),r.lap_count,r.session_count,
 COALESCE(s.matching_complete,false),COALESCE(s.playback_complete,false),COALESCE(s.playback_populated,false)
 FROM recordings r LEFT JOIN recording_match_summaries s ON s.recording_id=r.id
 AND s.user_pid=r.user_pid AND s.recording_sha256=$2
 WHERE r.id=$1`, result.RecordingID, result.RecordingSHA256)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if rows.Next() {
		var matched, projected, populated bool
		if err := rows.Scan(&result.SegmentEffortCount, &result.LapCount, &result.SessionCount,
			&matched, &projected, &populated); err != nil {
			return err
		}

		result.Status.Segments = models.SavedAnalysisStatus(matched, result.SegmentEffortCount > 0, result.MatchingError)
		result.Status.EffortViews = models.SavedAnalysisStatus(projected, populated, result.MatchingError)
		result.Status.Laps = models.SavedAnalysisStatus(true, result.LapCount > 0, nil)
	}

	return rows.Err()
}
