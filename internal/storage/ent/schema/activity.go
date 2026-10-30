package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

type Activity struct{ ent.Schema }

func (Activity) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Immutable(),
		field.UUID("owner_pid", uuid.UUID{}).Immutable(),
		field.String("title").NotEmpty(),
		field.Time("start_at"),
		field.String("location").Default(""),
		field.String("activity_type").NotEmpty(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (Activity) Indexes() []ent.Index {
	return []ent.Index{index.Fields("owner_pid", "start_at", "id")}
}
