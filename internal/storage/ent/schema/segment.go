package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

// Segment selects an owner's retained route and editable management fields.
// Guarded route replacement keeps its identity and creation time.
type Segment struct{ ent.Schema }

func (Segment) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Immutable(),
		field.UUID("user_pid", uuid.UUID{}).Immutable(),
		field.String("sha256").MinLen(64).MaxLen(64),
		field.String("source_uri").NotEmpty(),
		field.String("original_filename").NotEmpty(),
		field.String("format").NotEmpty(),
		field.String("title").NotEmpty().MaxLen(255),
		field.String("mode").Default("xc"),
		field.String("processing_status").Default(string(segment.ProcessingPending)),
		field.Bool("starred").Default(false),
		field.Float("distance_meters").Positive(),
		field.Float("elevation_change_m").Optional().Nillable(),
		field.Float("average_grade_percent").Optional().Nillable(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (Segment) Indexes() []ent.Index {
	return []ent.Index{index.Fields("user_pid", "sha256").Unique(), index.Fields("user_pid", "created_at", "id")}
}
