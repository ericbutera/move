package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// GatewayConnection is established by a separate authenticated connection flow, never by delivery.
type GatewayConnection struct{ ent.Schema }

func (GatewayConnection) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable(),
		field.Int("owner_id").Immutable(),
		field.String("app_id").NotEmpty(),
		field.UUID("link_id", uuid.UUID{}),
		field.UUID("connection_id", uuid.UUID{}),
		field.Int64("athlete_id").Positive(),
		field.Int64("generation").Positive(),
		field.Bool("enabled").Default(true),
	}
}

func (GatewayConnection) Edges() []ent.Edge {
	return []ent.Edge{edge.To("owner", User.Type).Field("owner_id").Unique().Required().Immutable()}
}

func (GatewayConnection) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("app_id", "owner_id").Unique(),
		index.Fields("app_id", "link_id").Unique(),
	}
}
