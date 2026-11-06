package activities

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

// Both detail surfaces read the same saved metrics, awards and playback readiness.
func readEffortPage(ctx context.Context, client *ent.Client, request models.ActivitySegmentRunsRequest,
	matchingError *string,
) (result []models.ActivitySegmentEffort, resultErr error) {
	query := `SELECT e.id,e.segment_id,s.title,e.duration_seconds,e.distance_m,
 e.first_sample,e.last_sample,e.ascent_m,e.average_grade_percent,st.rank,v.effort_id IS NOT NULL,
 COALESCE(v.point_count,0)>0,e.max_heart_rate_bpm,w.kind,w.personal_rank,g.rank,o.rank
 FROM segment_efforts e JOIN segments s ON s.id=e.segment_id
 LEFT JOIN segment_effort_views v ON v.effort_id=e.id
 LEFT JOIN segment_standings st ON st.effort_id=e.id
 LEFT JOIN segment_awards w ON w.effort_id=e.id
 LEFT JOIN segment_overall_standings g ON g.effort_id=e.id LEFT JOIN segment_overall_awards o ON o.effort_id=e.id
 WHERE e.recording_id=$1`

	arguments := []any{request.RecordingID, models.AnalysisPageSize, (request.Page - 1) * models.AnalysisPageSize}
	if request.SegmentID != uuid.Nil {
		query += " AND e.segment_id=$4"

		arguments = append(arguments, request.SegmentID)
	}

	query += " ORDER BY e.first_sample,e.last_sample,e.id LIMIT $2 OFFSET $3"

	rows, err := client.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = []models.ActivitySegmentEffort{}

	for rows.Next() {
		var (
			effort              models.ActivitySegmentEffort
			complete, populated bool
		)
		if err := rows.Scan(&effort.ID, &effort.SegmentID, &effort.Title, &effort.DurationSeconds, &effort.DistanceM,
			&effort.FirstSample, &effort.LastSample, &effort.AscentM, &effort.AverageGradePercent,
			&effort.PersonalRank, &complete, &populated, &effort.MaxHeartRateBPM, &effort.Award, &effort.EarnedPersonalRank, &effort.OverallRank, &effort.EarnedOverallRank); err != nil {
			return nil, err
		}

		effort.PlaybackStatus = models.SavedAnalysisStatus(complete, populated, matchingError)
		result = append(result, effort)
	}

	return result, rows.Err()
}
