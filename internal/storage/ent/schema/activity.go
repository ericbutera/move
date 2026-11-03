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

// Activity indexes immutable originals and the current versioned summary, independently of user edits.
type Activity struct{ ent.Schema }

func (Activity) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Immutable(),
		field.UUID("user_pid", uuid.UUID{}).Immutable(),
		field.String("sha256").MinLen(64).MaxLen(64).Immutable(),
		field.String("source_uri").NotEmpty().Immutable(),
		field.String("original_filename").Optional().Nillable().Immutable(),
		field.UUID("recording_id", uuid.UUID{}),
		field.String("sport").NotEmpty().GoType(activity.Sport("")),
		field.String("recording_sha256").MinLen(64).MaxLen(64),
		field.Int("schema_version").Positive(),
		field.Int("parser_version").Positive(),
		field.Time("started_at").Optional().Nillable(),
		field.String("edited_title").Optional().Nillable().NotEmpty(),
		field.String("edited_sport").Optional().Nillable().GoType(activity.Sport("")),
		field.String("activity_type").Default("training").GoType(activity.Type("")),
		field.String("description").Default(""),
		field.String("private_notes").Default(""),
		field.String("gear_name").Default(""),
		field.Time("deleted_at").Optional().Nillable(),
		field.String("edited_location_name").Optional().Nillable().NotEmpty(),
		field.String("resolved_location_name").Optional().Nillable().NotEmpty(),
		field.String("resolved_location_source").Optional().Nillable().NotEmpty(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (Activity) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_pid", "sha256").Unique(),
		index.Fields("user_pid", "started_at", "id"),
	}
}

func (Activity) Edges() []ent.Edge {
	return []ent.Edge{edge.To("recording", Recording.Type).Field("recording_id").Unique().Required()}
}
