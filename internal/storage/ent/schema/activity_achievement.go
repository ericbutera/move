package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// ActivityAchievement stores a selected recording's published earned-result count.
type ActivityAchievement struct{ ent.Schema }

func (ActivityAchievement) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).StorageKey("activity_id").Immutable(),
		field.UUID("recording_id", uuid.UUID{}),
		field.String("recording_sha256"),
		field.UUID("user_pid", uuid.UUID{}),
		field.Int("result_count"), field.Time("calculated_at"),
	}
}
