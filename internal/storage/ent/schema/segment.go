package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

// Segment retains a fixed uploaded definition. Only its title and operational status may change.
type Segment struct{ ent.Schema }

func (Segment) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Immutable(),
		field.UUID("user_pid", uuid.UUID{}).Immutable(),
		field.String("sha256").MinLen(64).MaxLen(64).Immutable(),
		field.String("source_uri").NotEmpty().Immutable(),
		field.String("original_filename").NotEmpty().Immutable(),
		field.String("format").NotEmpty().Immutable(),
		field.String("title").NotEmpty().MaxLen(255),
		field.String("mode").Default("xc").Immutable(),
		field.String("processing_status").Default(string(segment.ProcessingPending)),
		field.Bool("starred").Default(false).Immutable(),
		field.Float("distance_meters").Positive().Immutable(),
		field.Float("elevation_change_m").Optional().Nillable().Immutable(),
		field.Float("average_grade_percent").Optional().Nillable().Immutable(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (Segment) Indexes() []ent.Index {
	return []ent.Index{index.Fields("user_pid", "sha256").Unique(), index.Fields("user_pid", "created_at", "id")}
}
