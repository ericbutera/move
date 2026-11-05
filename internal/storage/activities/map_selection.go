package activities

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

func (repository *Repository) mapSelection(ctx context.Context, owner, id uuid.UUID) (
	result models.ActivityMap, resultErr error,
) {
	result.Segments.Overlays = []models.ActivityMapOverlay{}
	result.Climbs.Overlays = []models.ActivityMapOverlay{}

	rows, err := repository.client.QueryContext(ctx, `SELECT a.recording_id,a.recording_sha256,
 a.matching_error,a.climbs_error,m.matching_complete,COALESCE(m.map_status,'pending'),COALESCE(m.map_reason,''),
 c.available,COALESCE(c.map_status,'pending'),COALESCE(c.map_reason,'')
 FROM activities a JOIN recordings r ON r.id=a.recording_id AND r.sha256=a.recording_sha256
 LEFT JOIN recording_match_summaries m ON m.recording_id=a.recording_id AND m.activity_id=a.id
 AND m.user_pid=a.user_pid AND m.recording_sha256=a.recording_sha256
 LEFT JOIN recording_climb_results c ON c.recording_id=a.recording_id
 WHERE a.id=$1 AND a.user_pid=$2 AND a.deleted_at IS NULL`, id, owner)
	if err != nil {
		return result, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if !rows.Next() {
		return result, errors.Join(activity.ErrNotFound, rows.Err())
	}

	var matching, climbs sql.NullBool
	if err := rows.Scan(&result.RecordingID, &result.RecordingSHA256, &result.Segments.Error, &result.Climbs.Error,
		&matching, &result.Segments.Status, &result.Segments.UnavailableReason,
		&climbs, &result.Climbs.Status, &result.Climbs.UnavailableReason); err != nil {
		return result, err
	}

	if !matching.Bool {
		result.Segments.Status = models.SavedAnalysisStatus(false, false, result.Segments.Error)
	}

	if !climbs.Valid {
		result.Climbs.Status = models.SavedAnalysisStatus(false, false, result.Climbs.Error)
	} else if !climbs.Bool {
		result.Climbs.Status = "unavailable"
	}

	return result, rows.Err()
}
