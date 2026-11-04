package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// FitnessState records the earliest changed day and the last published day for an owner.
type FitnessState struct{ ent.Schema }

func (FitnessState) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "fitness_state"}}
}

func (FitnessState) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).StorageKey("user_pid").Immutable(),
		field.Time("dirty_from").SchemaType(map[string]string{dialect.Postgres: "date"}).Optional().Nillable(),
		field.Time("through_day").SchemaType(map[string]string{dialect.Postgres: "date"}).Optional().Nillable(),
		field.String("last_error").Optional().Nillable(),
	}
}
