package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// StravaConnection is established by a separate authenticated connection flow, never by delivery.
type StravaConnection struct{ ent.Schema }

func (StravaConnection) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable(),
		field.Int("user_id").Immutable(),
		field.String("app_id").NotEmpty(),
		field.UUID("link_id", uuid.UUID{}),
		field.UUID("connection_id", uuid.UUID{}),
		field.Int64("athlete_id").Positive(),
		field.Int64("generation").Positive(),
		field.Time("connected_at").Default(time.Now),
		field.Bool("backfill_pending").Default(true),
	}
}

func (StravaConnection) Edges() []ent.Edge {
	return []ent.Edge{edge.To("user", User.Type).Field("user_id").Unique().Required().Immutable()}
}

func (StravaConnection) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("app_id", "user_id").Unique(),
		index.Fields("app_id", "link_id").Unique(),
	}
}
