package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// SegmentPreference belongs to a rider, independently of the permanent shared definition.
type SegmentPreference struct{ ent.Schema }

func (SegmentPreference) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("user_pid", uuid.UUID{}).Immutable(),
		field.UUID("segment_id", uuid.UUID{}).Immutable(),
		field.Bool("starred").Default(false),
	}
}

func (SegmentPreference) Edges() []ent.Edge {
	return []ent.Edge{edge.To("segment", Segment.Type).Field("segment_id").Unique().Required().Immutable()}
}

func (SegmentPreference) Indexes() []ent.Index {
	return []ent.Index{index.Fields("user_pid", "segment_id").Unique()}
}
