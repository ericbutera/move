package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Activity records an original file without inventing parsed activity data.
type Activity struct{ ent.Schema }

func (Activity) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Immutable(),
		field.UUID("user_pid", uuid.UUID{}).Immutable(),
		field.String("filename").NotEmpty().Immutable(),
		field.String("object_key").NotEmpty().Immutable(),
		field.Int64("size").Positive().Immutable(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (Activity) Indexes() []ent.Index {
	return []ent.Index{index.Fields("user_pid", "created_at")}
}
