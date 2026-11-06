package activities

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

// SegmentGroups reads the matching stage's complete summaries, never a partial effort page.
func (repository *Repository) SegmentGroups(ctx context.Context, owner uuid.UUID,
	request models.ActivitySegmentsRequest, recordingID uuid.UUID,
) (models.ActivitySegmentGroups, error) {
	tx, err := repository.client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return models.ActivitySegmentGroups{}, err
	}

	result, published, err := selectedSegmentGroups(ctx, tx.Client(), owner, request, recordingID)
	if err == nil && published {
		result.Groups, err = (&Repository{client: tx.Client()}).readSegmentGroups(ctx, result)
	}

	if err != nil {
		return result, errors.Join(err, tx.Rollback())
	}

	return result, tx.Commit()
}

func (repository *Repository) readSegmentGroups(ctx context.Context, selection models.ActivitySegmentGroups,
) (groups []models.ActivitySegmentGroup, resultErr error) {
	rows, err := repository.client.QueryContext(ctx, `SELECT m.segment_id,s.title,s.starred,m.effort_count,
 e.id,e.duration_seconds,st.rank,m.peak_heart_rate_bpm,m.trend,w.kind,w.personal_rank
 FROM segment_match_results m JOIN segments s ON s.id=m.segment_id
 LEFT JOIN segment_efforts e ON e.id=m.best_effort_id AND e.recording_id=m.recording_id AND e.segment_id=m.segment_id
 LEFT JOIN segment_standings st ON st.effort_id=e.id
 LEFT JOIN segment_awards w ON w.effort_id=e.id
 WHERE m.recording_id=$1 AND m.effort_count>0 ORDER BY lower(s.title),s.id LIMIT $2 OFFSET $3`,
		selection.RecordingID, models.AnalysisPageSize, (selection.Page-1)*models.AnalysisPageSize)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	groups = []models.ActivitySegmentGroup{}

	for rows.Next() {
		var group models.ActivitySegmentGroup
		if err := rows.Scan(&group.SegmentID, &group.Title, &group.Starred, &group.EffortCount,
			&group.BestEffortID, &group.BestDurationSeconds, &group.PersonalRank,
			&group.PeakHeartRateBPM, &group.Trend, &group.Award, &group.EarnedPersonalRank); err != nil {
			return nil, err
		}

		groups = append(groups, group)
	}

	return groups, rows.Err()
}
