package segmentviews

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

// Retry resumes pending source summaries, even after an award leaves today's top ten.
func publishOverallActivitySummaries(ctx context.Context, client *ent.Client, id uuid.UUID) error {
	after := uuid.Nil
	for {
		references, err := pendingOverallSummaries(ctx, client, id, after)
		if err != nil {
			return err
		}

		byOwner := make(map[uuid.UUID][]activity.Reference)
		for _, reference := range references {
			byOwner[reference.UserID] = append(byOwner[reference.UserID], reference)
			after = reference.ID
		}

		for _, batch := range byOwner {
			if err := activities.NewRepository(client).CreateAchievementSummaries(ctx, batch); err != nil {
				return err
			}
		}

		if len(references) < 25 {
			return nil
		}
	}
}

func pendingOverallSummaries(ctx context.Context, client *ent.Client, id, after uuid.UUID) (references []activity.Reference, resultErr error) {
	rows, err := client.QueryContext(ctx, `SELECT DISTINCT a.id,a.recording_id,a.user_pid,a.recording_sha256
 FROM segment_overall_awards w JOIN activities a ON a.id=w.activity_id AND a.recording_id=w.recording_id AND a.deleted_at IS NULL
 JOIN recordings r ON r.id=a.recording_id AND r.sha256=a.recording_sha256
 LEFT JOIN activity_achievements h ON h.activity_id=a.id AND h.recording_id=a.recording_id AND h.recording_sha256=a.recording_sha256
 WHERE w.segment_id=$1 AND a.id>$2 AND (h.activity_id IS NULL OR h.result_count<>(
 SELECT count(*) FROM segment_awards p WHERE p.activity_id=a.id AND p.recording_id=a.recording_id AND p.user_pid=a.user_pid
 )+(
 SELECT count(*) FROM segment_overall_awards g WHERE g.activity_id=a.id AND g.recording_id=a.recording_id AND g.user_pid=a.user_pid
 )) ORDER BY a.id LIMIT 25`, id, after)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		var reference activity.Reference
		if err := rows.Scan(&reference.ID, &reference.RecordingID, &reference.UserID, &reference.SHA256); err != nil {
			return nil, err
		}

		references = append(references, reference)
	}

	return references, rows.Err()
}
