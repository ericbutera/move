package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// ActivityLoad stores the estimated load of one selected recording.
type ActivityLoad struct{ ent.Schema }

func (ActivityLoad) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).StorageKey("activity_id").Immutable(),
		field.UUID("user_pid", uuid.UUID{}).Immutable(),
		field.UUID("recording_id", uuid.UUID{}),
		field.String("recording_sha256"),
		field.Time("day").SchemaType(map[string]string{dialect.Postgres: "date"}),
		field.Float("training_load"),
		field.String("method"),
	}
}

func (ActivityLoad) Indexes() []ent.Index {
	return []ent.Index{index.Fields("user_pid", "day")}
}
