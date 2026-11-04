package activities

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// addHighlights batches a compact capped highlight list for the entire activity page.
func (repository *Repository) addHighlights(ctx context.Context, summaries []activity.Saved) (resultErr error) {
	ids := make([]uuid.UUID, 0, len(summaries))
	for index := range summaries {
		ids = append(ids, summaries[index].ID)
		summaries[index].AchievementHighlights = []activity.AchievementHighlight{}
	}

	if len(ids) == 0 {
		return nil
	}

	rows, err := repository.client.QueryContext(ctx, `SELECT a.id,
 EXISTS(SELECT 1 FROM activity_map_images m WHERE m.activity_id=a.id AND m.recording_id=a.recording_id),
 COALESCE((SELECT jsonb_agg(q.value) FROM (SELECT jsonb_build_object('effort_id',w.effort_id,
 'segment_id',w.segment_id,'segment_title',s.title,'kind',w.kind) value FROM segment_awards w
 JOIN segments s ON s.id=w.segment_id
 WHERE w.activity_id=a.id AND w.recording_id=a.recording_id
 ORDER BY w.started_at,w.started_at_ns,w.effort_id LIMIT 10) q),'[]'::jsonb)
 FROM activities a WHERE a.id=ANY($1)`, ids)
	if err != nil {
		return err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	positions := make(map[uuid.UUID]int, len(ids))
	for index, id := range ids {
		positions[id] = index
	}

	for rows.Next() {
		var id uuid.UUID

		var preview bool

		var raw []byte
		if err := rows.Scan(&id, &preview, &raw); err != nil {
			return err
		}

		index := positions[id]

		summaries[index].HasPreview = preview
		if err := json.Unmarshal(raw, &summaries[index].AchievementHighlights); err != nil {
			return err
		}
	}

	return rows.Err()
}
