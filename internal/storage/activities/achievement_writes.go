package activities

import (
	"context"
	"time"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/activityachievement"
	"github.com/google/uuid"
)

func writeAchievementSummaries(ctx context.Context, client *ent.Client, references []activity.Reference,
	selections map[uuid.UUID]activity.AchievementSelection,
) error {
	builders := make([]*ent.ActivityAchievementCreate, 0, len(references))
	calculatedAt := time.Now()

	for _, reference := range references {
		builders = append(builders, client.ActivityAchievement.Create().SetID(reference.ID).
			SetRecordingID(reference.RecordingID).SetRecordingSha256(reference.SHA256).SetUserPid(reference.UserID).
			SetResultCount(selections[reference.ID].Count).SetCalculatedAt(calculatedAt))
	}

	return client.ActivityAchievement.CreateBulk(builders...).
		OnConflictColumns(activityachievement.FieldID).UpdateNewValues().Exec(ctx)
}

func replaceAchievementHighlights(ctx context.Context, client *ent.Client, references []activity.Reference,
	selections map[uuid.UUID]activity.AchievementSelection,
) error {
	ids := make([]uuid.UUID, 0, len(references))
	// Keep this bounded batch in SQL: highlights use an (activity_id, position) key.
	insert := sql.Dialect(dialect.Postgres).Insert("activity_achievement_highlights").
		Columns("activity_id", "position", "effort_id", "segment_id", "personal_rank", "overall_rank", "earned_segment_title")
	count := 0

	for _, reference := range references {
		ids = append(ids, reference.ID)

		for position, highlight := range selections[reference.ID].Highlights {
			var personal, overall *int
			if highlight.OverallRank > 0 {
				overall = new(highlight.OverallRank)
			} else {
				personal = new(highlight.PersonalRank)
			}

			insert.Values(reference.ID, position, highlight.EffortID, highlight.SegmentID, personal, overall, highlight.SegmentTitle)

			count++
		}
	}

	if _, err := client.ExecContext(ctx,
		"DELETE FROM activity_achievement_highlights WHERE activity_id=ANY($1)", ids); err != nil {
		return err
	}

	if count == 0 {
		return nil
	}

	query, arguments := insert.Query()
	_, err := client.ExecContext(ctx, query, arguments...)

	return err
}
