package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// FeatureFlag stores explicitly declared flags. No flags are seeded automatically.
type FeatureFlag struct{ ent.Schema }

func (FeatureFlag) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").StorageKey("key").NotEmpty().MaxLen(100).Immutable(),
		field.Bool("enabled").Default(false),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}
