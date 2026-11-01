package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Activity stores the user-owned recording metadata alongside its object storage reference.
type Activity struct{ ent.Schema }

func (Activity) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable(),
		field.UUID("user_pid", uuid.UUID{}).Immutable(),
		field.String("sha256").MinLen(64).MaxLen(64).Immutable(),
		field.String("storage_uri").NotEmpty().Immutable().Comment("Object storage URI, not geographic location."),
		field.String("original_filename").Optional().Nillable().NotEmpty().Immutable().
			Comment("Original source filename for title fallback and downloads, when available."),
		field.String("title").NotEmpty().Comment("Recorded title, falling back to the original filename when absent."),
		field.Time("start_at").Optional().Nillable().Comment("Recorded activity start time; unknown stays NULL."),
		field.String("location").Optional().Nillable().NotEmpty().
			Comment("Geographic locality, such as city, region or country; unknown stays NULL."),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (Activity) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_pid", "sha256").Unique(),
		index.Fields("user_pid", "created_at"),
	}
}
