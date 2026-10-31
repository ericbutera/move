package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

type ActivitySource struct{ ent.Schema }

func (ActivitySource) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Immutable(),
		field.UUID("owner_pid", uuid.UUID{}).Immutable(),
		field.String("filename").NotEmpty().Immutable(),
		field.String("object_key").Default("").Immutable(),
		field.String("sha256").MinLen(64).MaxLen(64).Immutable(),
		field.Int64("size").Positive().Immutable(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (ActivitySource) Indexes() []ent.Index {
	return []ent.Index{index.Fields("owner_pid", "sha256")}
}

func (ActivitySource) Edges() []ent.Edge { return []ent.Edge{edge.To("imports", ActivityImport.Type)} }
