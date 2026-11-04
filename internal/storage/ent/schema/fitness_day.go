package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// FitnessDay stores one owner's daily load and resulting model state.
type FitnessDay struct{ ent.Schema }

func (FitnessDay) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "fitness_daily"}}
}

func (FitnessDay) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable(),
		field.UUID("user_pid", uuid.UUID{}).Immutable(),
		field.Time("day").SchemaType(map[string]string{dialect.Postgres: "date"}).Immutable(),
		field.Float("training_load"),
		field.Int("activity_count"),
		field.Int("estimated_count"),
		field.Float("fitness"),
		field.Float("fatigue"),
		field.Float("form"),
	}
}

func (FitnessDay) Indexes() []ent.Index {
	return []ent.Index{index.Fields("user_pid", "day").Unique()}
}
