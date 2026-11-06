package activities

import (
	"context"
	"errors"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// Read the saved count and chosen references, resolving only current titles.
// The original page references prevent mixing a replacement's output into an old summary.
func (repository *Repository) addHighlights(ctx context.Context, summaries []activity.Saved,
	references []activity.Reference,
) (resultErr error) {
	if len(references) == 0 {
		return nil
	}

	ids, recordingIDs := make([]uuid.UUID, 0, len(references)), make([]uuid.UUID, 0, len(references))
	hashes := make([]string, 0, len(references))
	positions := make(map[uuid.UUID]int, len(references))

	for index, reference := range references {
		ids, recordingIDs = append(ids, reference.ID), append(recordingIDs, reference.RecordingID)
		hashes = append(hashes, reference.SHA256)
		positions[reference.ID] = index
		summaries[index].AchievementHighlights = []activity.AchievementHighlight{}
	}

	rows, err := repository.client.QueryContext(ctx, `SELECT requested.id,
 EXISTS(SELECT 1 FROM activity_map_images m WHERE m.activity_id=requested.id AND m.recording_id=requested.recording_id),
 p.result_count,p.calculated_at,h.effort_id,h.segment_id,h.personal_rank,COALESCE(s.title,h.earned_segment_title),h.overall_rank
 FROM unnest($1::uuid[],$2::uuid[],$3::text[]) requested(id,recording_id,sha256)
 LEFT JOIN activity_achievements p ON p.activity_id=requested.id AND p.recording_id=requested.recording_id
 AND p.recording_sha256=requested.sha256 AND p.user_pid=$4
 LEFT JOIN activity_achievement_highlights h ON h.activity_id=p.activity_id
 LEFT JOIN segments s ON s.id=h.segment_id
 ORDER BY requested.id,h.position`, ids, recordingIDs, hashes, references[0].UserID)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		var id uuid.UUID

		var preview bool

		var count *int

		var calculated *time.Time

		var effortID, segmentID *uuid.UUID

		var rank, overall *int

		var title *string
		if err := rows.Scan(&id, &preview, &count, &calculated, &effortID, &segmentID, &rank, &title, &overall); err != nil {
			return err
		}

		value := &summaries[positions[id]]
		value.HasPreview, value.AchievementCount, value.AchievementsCalculatedAt = preview, count, calculated

		if effortID == nil || title == nil {
			continue
		}

		personalRank, overallRank := 0, 0
		if rank != nil {
			personalRank = *rank
		}

		if overall != nil {
			overallRank = *overall
		}

		value.AchievementHighlights = append(value.AchievementHighlights, activity.AchievementHighlight{
			EffortID: *effortID, SegmentID: *segmentID, PersonalRank: personalRank, OverallRank: overallRank, SegmentTitle: *title,
		})
	}

	return rows.Err()
}
