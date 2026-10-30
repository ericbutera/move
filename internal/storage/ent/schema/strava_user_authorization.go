package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// StravaUserAuthorization binds an authorization to a Move owner and initiating browser.
type StravaUserAuthorization struct{ ent.Schema }

func (StravaUserAuthorization) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable(),
		field.Int("owner_id").Immutable(),
		field.String("app_id").NotEmpty().Immutable(),
		field.String("authorization_id").NotEmpty(),
		field.String("state_hash").MaxLen(64).NotEmpty(),
		field.String("browser_hash").MaxLen(64).NotEmpty(),
		field.Time("expires_at"),
		field.Bool("completed").Default(false),
	}
}

func (StravaUserAuthorization) Edges() []ent.Edge {
	return []ent.Edge{edge.To("owner", User.Type).Field("owner_id").Unique().Required().Immutable()}
}

func (StravaUserAuthorization) Indexes() []ent.Index {
	return []ent.Index{index.Fields("app_id", "owner_id").Unique()}
}
