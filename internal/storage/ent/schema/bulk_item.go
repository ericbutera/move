package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/ericbutera/move/internal/bulk/archive"
	"github.com/google/uuid"
)

// BulkItem stores one inventory entry and its committed import outcome.
type BulkItem struct{ ent.Schema }

func (BulkItem) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Immutable(),
		field.UUID("job_id", uuid.UUID{}).Immutable(),
		field.UUID("owner_pid", uuid.UUID{}).Immutable(),
		field.Int("sequence").Immutable().NonNegative(),
		field.JSON("entry", archive.Entry{}).Immutable(),
		field.String("status").Default("pending"),
		field.Int64("source_size").Default(0).NonNegative(),
		field.String("error").Default(""),
		field.JSON("result", &activityimport.Result{}).Optional(),
	}
}

func (BulkItem) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("job_id", "sequence").Unique(),
		index.Fields("owner_pid", "job_id", "status", "sequence"),
	}
}
