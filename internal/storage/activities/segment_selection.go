package activities

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

func selectedSegmentGroups(ctx context.Context, client *ent.Client, owner uuid.UUID,
	request models.ActivitySegmentsRequest, recordingID uuid.UUID,
) (result models.ActivitySegmentGroups, published bool, resultErr error) {
	result = models.ActivitySegmentGroups{
		RecordingID: recordingID, Page: request.Page,
		PerPage: models.AnalysisPageSize, Groups: []models.ActivitySegmentGroup{},
	}

	rows, err := client.QueryContext(ctx, `SELECT a.recording_sha256,a.matching_error,m.segment_count,m.matching_complete
 FROM activities a JOIN recordings r ON r.id=a.recording_id AND r.sha256=a.recording_sha256
 LEFT JOIN recording_match_summaries m ON m.recording_id=a.recording_id AND m.activity_id=a.id
 AND m.user_pid=a.user_pid AND m.recording_sha256=a.recording_sha256
 WHERE a.id=$1 AND a.user_pid=$2 AND a.recording_id=$3 AND a.deleted_at IS NULL`, request.ID, owner, recordingID)
	if err != nil {
		return result, false, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if !rows.Next() {
		return result, false, errors.Join(activity.ErrNotFound, rows.Err())
	}

	var (
		total    sql.NullInt64
		complete sql.NullBool
	)
	if err := rows.Scan(&result.RecordingSHA256, &result.Error, &total, &complete); err != nil {
		return result, false, err
	}

	result.Total = int(total.Int64)
	result.Status = models.SavedAnalysisStatus(complete.Bool, result.Total > 0, result.Error)

	return result, total.Valid, rows.Err()
}
