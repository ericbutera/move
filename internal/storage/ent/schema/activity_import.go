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

// ActivityImport stores the import decision, not a second work queue.
type ActivityImport struct{ ent.Schema }

func (ActivityImport) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Immutable(),
		field.UUID("owner_pid", uuid.UUID{}).Immutable(),
		field.UUID("source_id", uuid.UUID{}).Immutable(),
		field.Bool("allow_duplicates").Immutable(),
		field.String("status").NotEmpty(),
		field.Time("start_at"),
		field.Time("end_at"),
		field.UUID("activity_id", uuid.UUID{}).Optional().Nillable(),
		field.JSON("metadata", activities.Metadata{}),
		field.JSON("duplicates", []activities.Duplicate{}),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (ActivityImport) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("owner_pid", "source_id"),
		index.Fields("owner_pid", "end_at", "start_at"),
	}
}

func (ActivityImport) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("source", ActivitySource.Type).Ref("imports").
			Field("source_id").Unique().Required().Immutable(),
	}
}
