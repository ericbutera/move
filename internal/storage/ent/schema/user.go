package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// User stores the Move user's identity.
type User struct{ ent.Schema }

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("oidc_issuer").NotEmpty().Immutable(),
		field.String("oidc_subject").NotEmpty().Immutable(),
		field.UUID("pid", uuid.UUID{}).Default(uuid.New).Unique().Immutable(),
		field.String("email").NotEmpty().Unique(),
		field.String("name").NotEmpty(),
		field.Enum("unit_system").Values("metric", "imperial", "mixed").Default("imperial"),
		field.Bool("is_admin").Default(false),
		field.Bool("disabled").Default(false),
		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

func (User) Indexes() []ent.Index {
	return []ent.Index{index.Fields("oidc_issuer", "oidc_subject").Unique()}
}
