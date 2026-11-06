package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// SegmentAward is an immutable personal result earned by a saved effort.
type SegmentAward struct{ ent.Schema }

func (SegmentAward) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).StorageKey("effort_id").Immutable(),
		field.String("kind"),
		field.UUID("activity_id", uuid.UUID{}),
		field.UUID("recording_id", uuid.UUID{}),
		field.UUID("segment_id", uuid.UUID{}),
		field.UUID("user_pid", uuid.UUID{}),
		field.Time("started_at"),
		field.Int("started_at_ns").Default(0),
		field.Float("duration_seconds"),
		field.Int("personal_rank").Min(1).Max(10),
	}
}
