package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// Activity indexes immutable originals and the saved summary, independently of user edits.
type Activity struct{ ent.Schema }

func (Activity) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Immutable(),
		field.UUID("user_pid", uuid.UUID{}).Immutable(),
		field.String("sha256").MinLen(64).MaxLen(64),
		field.UUID("recording_id", uuid.UUID{}),
		field.String("sport").NotEmpty().GoType(activity.Sport("")),
		field.String("recording_sha256").MinLen(64).MaxLen(64),
		field.Time("started_at").Optional().Nillable(),
		field.String("edited_title").Optional().Nillable().NotEmpty(),
		field.String("edited_sport").Optional().Nillable().GoType(activity.Sport("")),
		field.String("activity_type").Default("training").GoType(activity.Type("")),
		field.String("matching_error").Optional().Nillable(),
		field.String("views_error").Optional().Nillable(),
		field.String("climbs_error").Optional().Nillable(),
		field.String("heart_rate_zones_error").Optional().Nillable(),
		field.String("fitness_error").Optional().Nillable(),
		field.String("description").Default(""),
		field.String("private_notes").Default(""),
		field.String("gear_name").Default(""),
		field.Time("deleted_at").Optional().Nillable(),
		field.String("source").Default(activity.SourceFile).Immutable(),
		field.String("source_id").Default("").Immutable(),
		field.String("edited_location_name").Optional().Nillable().NotEmpty(),
		field.String("resolved_location_name").Optional().Nillable().NotEmpty(),
		field.String("resolved_location_source").Optional().Nillable().NotEmpty(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (Activity) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_pid", "sha256").Unique(),
		index.Fields("user_pid", "source", "source_id"),
		index.Fields("user_pid", "started_at", "id"),
	}
}

func (Activity) Edges() []ent.Edge {
	return []ent.Edge{edge.To("recording", Recording.Type).Field("recording_id").Unique().Required()}
}
