package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// Recording stores one parsed original; output stages may advance until completion.
type Recording struct{ ent.Schema }

func (Recording) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Immutable(),
		field.String("source").Default("").Immutable(),
		field.String("source_id").Default("").Immutable(),
		field.UUID("user_pid", uuid.UUID{}).Immutable(),
		field.String("source_sha256").MinLen(64).MaxLen(64).Immutable(),
		field.String("source_uri").NotEmpty().Immutable(),
		field.String("original_filename").Immutable(),
		field.String("metadata_uri").Optional().Nillable().Immutable(),
		field.String("metadata_sha256").Optional().Nillable().Immutable(),
		field.String("sha256").MinLen(64).MaxLen(64),
		field.String("kind").Immutable(),
		field.Int("stage").Default(activity.RecordingComplete),
		field.Int("lap_count").NonNegative().Default(0),
		field.Int("session_count").NonNegative().Default(0),
		field.String("type_vocabulary"),
		field.String("type_provider"),
		field.String("source_sport"),
		field.String("source_subsport"),
		field.String("provider_sport_type"),
		field.String("provider_legacy_type"),
		field.Bool("provider_trainer").Optional().Nillable(),
		field.String("title").NotEmpty(),
		field.Time("started_at").Optional().Nillable(),
		field.Int("started_at_ns").Default(0),
		field.Time("ended_at").Optional().Nillable(),
		field.Time("native_started_at").Optional().Nillable(),
		field.Time("native_timestamp").Optional().Nillable(),
		field.String("started_at_source").Optional().Nillable(),
		field.String("ended_at_source").Optional().Nillable(),
		field.Bool("timing_bounds_conflict").Default(false),
		field.Bool("timing_elapsed_conflict").Default(false),
		field.Int("ended_at_ns").Default(0),
		field.Int("utc_offset_seconds").Optional().Nillable(),
		field.String("timezone").Optional().Nillable(),
		field.String("location_name").Optional().Nillable(),
		field.String("location_source").Optional().Nillable(),
		field.String("sport").NotEmpty().GoType(activity.Sport("")),
		field.Bool("indoor").Optional().Nillable(),
		field.Bool("virtual").Optional().Nillable(),
		field.Bool("outdoor").Optional().Nillable(),
		field.Bool("assisted").Optional().Nillable(),
		field.Float("energy_j").Optional().Nillable(),
		field.String("energy_source").Optional().Nillable(),
		field.Float("distance_m").Optional().Nillable(),
		field.String("distance_source").Optional().Nillable(),
		field.Float("elapsed_seconds").Optional().Nillable(),
		field.String("elapsed_source").Optional().Nillable(),
		field.Float("timer_seconds").Optional().Nillable(),
		field.String("timer_source").Optional().Nillable(),
		field.Float("moving_seconds").Optional().Nillable(),
		field.String("moving_source").Optional().Nillable(),
		field.Float("ascent_m").Optional().Nillable(),
		field.String("ascent_source").Optional().Nillable(),
		field.Float("descent_m").Optional().Nillable(),
		field.String("descent_source").Optional().Nillable(),
		field.Float("average_speed_mps").Optional().Nillable(),
		field.String("average_speed_source").Optional().Nillable(),
		field.Float("max_speed_mps").Optional().Nillable(),
		field.String("max_speed_source").Optional().Nillable(),
		field.Float("average_heart_rate_bpm").Optional().Nillable(),
		field.String("average_heart_rate_source").Optional().Nillable(),
		field.Float("max_heart_rate_bpm").Optional().Nillable(),
		field.String("max_heart_rate_source").Optional().Nillable(),
		field.Float("average_cadence_rpm").Optional().Nillable(),
		field.String("average_cadence_source").Optional().Nillable(),
		field.Float("max_cadence_rpm").Optional().Nillable(),
		field.String("max_cadence_source").Optional().Nillable(),
		field.Float("average_power_w").Optional().Nillable(),
		field.String("average_power_source").Optional().Nillable(),
		field.Float("max_power_w").Optional().Nillable(),
		field.String("max_power_source").Optional().Nillable(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (Recording) Indexes() []ent.Index {
	return []ent.Index{index.Fields("user_pid", "source_sha256")}
}
