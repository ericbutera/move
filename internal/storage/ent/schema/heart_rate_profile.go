package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// HeartRateProfile stores explicit athlete settings; an all-null set disables zones from that date.
type HeartRateProfile struct{ ent.Schema }

func (HeartRateProfile) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("user_pid", uuid.UUID{}).Immutable(),
		field.Time("effective_at").Immutable(),
		field.Int("ceiling_1").Min(40).Max(240).Optional().Nillable(),
		field.Int("ceiling_2").Min(40).Max(240).Optional().Nillable(),
		field.Int("ceiling_3").Min(40).Max(240).Optional().Nillable(),
		field.Int("ceiling_4").Min(40).Max(240).Optional().Nillable(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

func (HeartRateProfile) Indexes() []ent.Index {
	return []ent.Index{index.Fields("user_pid", "effective_at").Unique()}
}
