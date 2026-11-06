package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// SegmentEffort stores one accepted traversal and its frozen earned result.
type SegmentEffort struct{ ent.Schema }

func (SegmentEffort) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Immutable(),
		field.UUID("segment_id", uuid.UUID{}),
		field.UUID("recording_id", uuid.UUID{}),
		field.UUID("activity_id", uuid.UUID{}),
		field.UUID("user_pid", uuid.UUID{}),
		field.Int("first_sample"), field.Int("last_sample"),
		field.Float("distance_m"),
		field.Float("duration_seconds").Optional().Nillable(),
		field.Float("ascent_m").Optional().Nillable(),
		field.Float("average_grade_percent").Optional().Nillable(),
		field.Time("started_at").Optional().Nillable(),
		field.Int("started_at_ns").Default(0),
		field.Float("max_heart_rate_bpm").Optional().Nillable(),
		field.String("earned_award").Optional().Nillable(),
		field.Int("earned_personal_rank").Optional().Nillable().Min(1).Max(10),
	}
}
