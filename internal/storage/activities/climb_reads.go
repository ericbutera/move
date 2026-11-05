package activities

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

func readClimbs(ctx context.Context, client *ent.Client, request models.AnalysisRequest,
	result *models.ActivityAnalysis,
) (resultErr error) {
	if err := readClimbStatus(ctx, client, result); err != nil {
		return err
	}

	rows, err := client.QueryContext(ctx, `SELECT id,sequence,first_sample,last_sample,progress_part,
 start_distance_m,end_distance_m,distance_m,duration_seconds,ascent_m,gain_m,average_grade_percent
 FROM recording_climbs WHERE recording_id=$1 ORDER BY sequence LIMIT $2 OFFSET $3`,
		result.RecordingID, models.AnalysisPageSize, (max(request.ClimbPage, 1)-1)*models.AnalysisPageSize)
	if err != nil {
		return err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		climb := models.ActivityClimb{ActivityID: request.ID}
		if err := rows.Scan(&climb.ID, &climb.Sequence, &climb.FirstSample, &climb.LastSample, &climb.ProgressPart,
			&climb.StartDistanceM, &climb.EndDistanceM, &climb.DistanceM, &climb.DurationSeconds,
			&climb.AscentM, &climb.GainM, &climb.AverageGradePercent); err != nil {
			return err
		}

		result.Climbs = append(result.Climbs, climb)
	}

	return rows.Err()
}

func readClimbStatus(ctx context.Context, client *ent.Client, result *models.ActivityAnalysis) (resultErr error) {
	result.Status.Climbs = models.SavedAnalysisStatus(false, false, result.ClimbsError)

	rows, err := client.QueryContext(ctx,
		"SELECT available,climb_count FROM recording_climb_results WHERE recording_id=$1", result.RecordingID)
	if err != nil {
		return err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if rows.Next() {
		var available bool
		if err := rows.Scan(&available, &result.ClimbCount); err != nil {
			return err
		}

		result.Status.Climbs = models.SavedAnalysisStatus(true, result.ClimbCount > 0, nil)
		if !available {
			result.Status.Climbs = "unavailable"
		}
	}

	return rows.Err()
}

// ClimbRoute reads one saved overlay only while its recording is still selected.
func (repository *Repository) ClimbRoute(ctx context.Context, owner uuid.UUID,
	request models.ClimbRouteRequest,
) (result activity.Route, resultErr error) {
	rows, err := repository.client.QueryContext(ctx, `SELECT c.display_status,c.display_unavailable_reason,
 CASE WHEN c.display_status='ready' THEN ST_AsGeoJSON(c.route,15) END FROM recording_climbs c
 JOIN activities a ON a.recording_id=c.recording_id
 JOIN recordings r ON r.id=a.recording_id AND r.sha256=a.recording_sha256
 WHERE a.id=$1 AND a.user_pid=$2 AND a.deleted_at IS NULL AND c.id=$3`,
		request.ID, owner, request.ClimbID)
	if err != nil {
		return result, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if !rows.Next() {
		return result, errors.Join(activity.ErrNotFound, rows.Err())
	}

	result.Parts = []activity.RoutePart{}

	var encoded *string
	if err := rows.Scan(&result.Status, &result.UnavailableReason, &encoded); err != nil {
		return result, err
	}

	if encoded != nil {
		result.Parts, err = decodeRouteGeometry(*encoded)
	}

	return result, errors.Join(rows.Err(), err)
}
