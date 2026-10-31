package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// StravaReceipt deliberately survives removal of owner/connection records.
type StravaReceipt struct{ ent.Schema }

func (StravaReceipt) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable(),
		field.UUID("delivery_id", uuid.UUID{}).Unique().Immutable(),
		field.UUID("event_id", uuid.UUID{}).Immutable(),
		field.String("app_id").NotEmpty().Immutable(),
		field.UUID("owner_pid", uuid.UUID{}).Immutable(),
		field.Bytes("payload").NotEmpty().Immutable(),
		field.String("payload_sha256").MinLen(64).MaxLen(64).Immutable(),
		field.String("workflow_id").NotEmpty().Immutable(),
		field.Bytes("response").Optional(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}
