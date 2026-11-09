package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// SegmentStanding stores today's personal leaderboard position independently of earned history.
type SegmentStanding struct{ ent.Schema }

func (SegmentStanding) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).StorageKey("effort_id").Immutable(),
		field.Int("rank"),
		field.Float("percentile").Range(0, 100).Optional().Nillable(),
		field.UUID("activity_id", uuid.UUID{}),
		field.UUID("recording_id", uuid.UUID{}),
		field.UUID("segment_id", uuid.UUID{}),
		field.UUID("user_pid", uuid.UUID{}),
		field.Time("started_at").Optional().Nillable(),
		field.Int("started_at_ns").Default(0),
		field.Float("duration_seconds"),
	}
}
