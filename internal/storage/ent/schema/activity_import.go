package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/ericbutera/move/internal/activities"
	"github.com/google/uuid"
)

// ActivityImport stores one processing attempt and its outcome.
type ActivityImport struct{ ent.Schema }

func (ActivityImport) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Immutable(),
		field.UUID("user_pid", uuid.UUID{}).Immutable(),
		field.UUID("activity_file_id", uuid.UUID{}).Immutable(),
		field.String("status").NotEmpty(),
		field.Time("start_at").Optional(),
		field.Time("end_at").Optional(),
		field.UUID("activity_id", uuid.UUID{}).Optional().Nillable(),
		field.JSON("parsed_activity", activities.ParsedActivity{}).Optional(),
		field.String("error").Default(""),
		field.JSON("duplicates", []activities.Duplicate{}),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (ActivityImport) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_pid", "activity_file_id"),
		index.Fields("user_pid", "created_at", "id"),
		index.Fields("user_pid", "end_at", "start_at"),
	}
}

func (ActivityImport) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("activity_file", ActivityFile.Type).Ref("imports").
			Field("activity_file_id").Unique().Required().Immutable(),
	}
}
