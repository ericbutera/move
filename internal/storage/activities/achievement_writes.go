package activities

import (
	"context"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

func writeAchievementSummaries(ctx context.Context, client *ent.Client, references []activity.Reference,
	selections map[uuid.UUID]activity.AchievementSelection,
) error {
	insert := sql.Dialect(dialect.Postgres).Insert("activity_achievements").Columns(
		"activity_id", "recording_id", "recording_sha256", "user_pid", "result_count", "calculated_at")

	for _, reference := range references {
		insert.Values(reference.ID, reference.RecordingID, reference.SHA256, reference.UserID,
			selections[reference.ID].Count, sql.Expr("CURRENT_TIMESTAMP"))
	}

	insert.OnConflict(sql.ConflictColumns("activity_id"), sql.ResolveWithNewValues())
	query, arguments := insert.Query()
	_, err := client.ExecContext(ctx, query, arguments...)

	return err
}

func replaceAchievementHighlights(ctx context.Context, client *ent.Client, references []activity.Reference,
	selections map[uuid.UUID]activity.AchievementSelection,
) error {
	ids := make([]uuid.UUID, 0, len(references))
	insert := sql.Dialect(dialect.Postgres).Insert("activity_achievement_highlights").
		Columns("activity_id", "position", "effort_id", "segment_id", "personal_rank")
	count := 0

	for _, reference := range references {
		ids = append(ids, reference.ID)

		for position, highlight := range selections[reference.ID].Highlights {
			insert.Values(reference.ID, position, highlight.EffortID, highlight.SegmentID, highlight.PersonalRank)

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
