package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

type ActivityFile struct{ ent.Schema }

func (ActivityFile) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Immutable(),
		field.UUID("user_pid", uuid.UUID{}).Immutable(),
		field.String("filename").NotEmpty().Immutable(),
		field.String("object_key").Default("").Immutable(),
		field.String("sha256").MinLen(64).MaxLen(64).Immutable(),
		field.Int64("size").Positive().Immutable(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (ActivityFile) Indexes() []ent.Index {
	return []ent.Index{index.Fields("user_pid", "sha256")}
}

func (ActivityFile) Edges() []ent.Edge { return []ent.Edge{edge.To("imports", ActivityImport.Type)} }
