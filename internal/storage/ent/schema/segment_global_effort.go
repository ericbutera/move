package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// SegmentGlobalEffort maps the existing compact, source-qualified global fact table.
type SegmentGlobalEffort struct{ ent.Schema }

func (SegmentGlobalEffort) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).StorageKey("effort_id").Immutable(),
		field.UUID("segment_id", uuid.UUID{}).Immutable(),
		field.UUID("recording_id", uuid.UUID{}).Immutable(),
		field.UUID("activity_id", uuid.UUID{}).Immutable(),
		field.UUID("user_pid", uuid.UUID{}).Immutable(),
		field.Time("started_at").Immutable(),
		field.Int("started_at_ns").Min(0).Max(999).Immutable(),
		field.Float("duration_seconds").Positive().Immutable(),
	}
}

func (SegmentGlobalEffort) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("segment_id", "user_pid", "duration_seconds", "started_at", "started_at_ns", "id"),
		index.Fields("segment_id", "duration_seconds", "started_at", "started_at_ns", "id"),
		index.Fields("activity_id"), index.Fields("recording_id"),
	}
}
