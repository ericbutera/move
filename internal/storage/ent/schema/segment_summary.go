package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// SegmentSummary stores the last completed leaderboard totals.
type SegmentSummary struct{ ent.Schema }

func (SegmentSummary) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable(),
		field.UUID("segment_id", uuid.UUID{}).Immutable(),
		field.UUID("user_pid", uuid.UUID{}),
		field.Int("effort_count"), field.Int("timed_effort_count"),
		field.Float("best_seconds").Optional().Nillable(),
		field.Time("calculated_at"),
		field.Time("progress_calculated_at").Optional().Nillable(),
		field.Time("progress_context_calculated_at").Optional().Nillable(),
	}
}

func (SegmentSummary) Indexes() []ent.Index {
	return []ent.Index{index.Fields("segment_id", "user_pid").Unique()}
}
