package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// SegmentPeriodBest retains a saved calendar-period winner and its source references.
type SegmentPeriodBest struct{ ent.Schema }

func (SegmentPeriodBest) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable(),
		field.UUID("segment_id", uuid.UUID{}),
		field.UUID("user_pid", uuid.UUID{}),
		field.String("grain"),
		field.Time("period_start"),
		field.UUID("effort_id", uuid.UUID{}),
		field.UUID("activity_id", uuid.UUID{}),
		field.UUID("recording_id", uuid.UUID{}),
		field.Time("started_at"),
		field.Int("started_at_ns").Default(0),
		field.Float("duration_seconds").Positive(),
		field.Float("percentile").Range(0, 100).Optional().Nillable(),
		field.Float("improvement_previous_seconds").Optional().Nillable(),
		field.Float("improvement_first_seconds"),
	}
}

func (SegmentPeriodBest) Indexes() []ent.Index {
	return []ent.Index{index.Fields("segment_id", "user_pid", "grain", "period_start").Unique()}
}
