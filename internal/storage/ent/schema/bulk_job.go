package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/ericbutera/move/internal/bulk/archive"
	"github.com/google/uuid"
)

// BulkJob stores independent archive inventory and processing checkpoints.
type BulkJob struct{ ent.Schema }

func (BulkJob) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Immutable(),
		field.UUID("owner_pid", uuid.UUID{}).Immutable(),
		field.String("filename").Immutable(),
		field.String("provider").Immutable(),
		field.String("status").Default("uploading"),
		field.String("error").Default(""),
		field.String("attempt_id").Default(""),
		field.JSON("scan", archive.Checkpoint{}).Default(archive.Checkpoint{}),
		field.Bool("inventoried").Default(false),
		field.Int64("retained_bytes").Default(0).NonNegative(),
		field.Int("next").Default(0).NonNegative(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (BulkJob) Indexes() []ent.Index {
	return []ent.Index{index.Fields("owner_pid", "created_at", "id")}
}
