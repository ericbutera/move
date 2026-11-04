package activities

import (
	"context"
	"encoding/json"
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

	rows, err := client.QueryContext(ctx, `SELECT available,
 (SELECT count(*) FROM recording_climbs WHERE recording_id=$1)
 FROM recording_climb_results WHERE recording_id=$1`, result.RecordingID)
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
	rows, err := repository.client.QueryContext(ctx, `SELECT c.route_status,c.route_unavailable_reason,
 COALESCE(ST_NumGeometries(c.route),0),COALESCE(ST_NPoints(c.route),0),
 CASE WHEN ST_NPoints(c.route)<=$4 AND ST_NumGeometries(c.route)<=$5
 THEN ST_AsGeoJSON(c.route,15) END FROM recording_climbs c
 JOIN activities a ON a.recording_id=c.recording_id
 JOIN recordings r ON r.id=a.recording_id AND r.sha256=a.recording_sha256
 WHERE a.id=$1 AND a.user_pid=$2 AND a.deleted_at IS NULL AND c.id=$3`, request.ID, owner, request.ClimbID,
		activity.MaxRouteDisplayPoints, activity.MaxRouteDisplayParts)
	if err != nil {
		return result, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if !rows.Next() {
		return result, errors.Join(activity.ErrNotFound, rows.Err())
	}

	var status, reason string

	var parts, points int

	var encoded *string
	if err := rows.Scan(&status, &reason, &parts, &points, &encoded); err != nil {
		return result, err
	}

	result = activity.NewRouteDisplay(parts, points)
	if status == "unavailable" {
		result.Status, result.UnavailableReason = status, reason
	}

	if encoded != nil {
		result.Parts, err = decodeClimbGeometry(*encoded)
	}

	return result, errors.Join(rows.Err(), err)
}

func decodeClimbGeometry(encoded string) ([]activity.RoutePart, error) {
	var geometry struct {
		Coordinates [][][2]float64 `json:"coordinates"`
	}
	if err := json.Unmarshal([]byte(encoded), &geometry); err != nil {
		return nil, err
	}

	parts := make([]activity.RoutePart, 0, len(geometry.Coordinates))
	for _, coordinates := range geometry.Coordinates {
		parts = append(parts, routePart(coordinates))
	}

	return parts, nil
}
