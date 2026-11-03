package recordings

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
)

func timingFields(timing *activity.Timing) map[string]any {
	fields := map[string]any{
		"native_started_at": nil, "native_ended_at": nil,
		"started_at_source": nil, "ended_at_source": nil,
		"timing_bounds_conflict": false, "timing_elapsed_conflict": false,
	}

	if timing != nil {
		fields["native_started_at"], fields["native_ended_at"] = timing.NativeStartedAt, timing.NativeEndedAt
		fields["started_at_source"], fields["ended_at_source"] = timing.StartSource, timing.EndSource
		fields["timing_bounds_conflict"], fields["timing_elapsed_conflict"] = timing.BoundsConflict, timing.ElapsedConflict
	}

	return fields
}

func timingFromHeader(row *ent.Recording) *activity.Timing {
	if row.StartedAtSource == nil && row.EndedAtSource == nil {
		return nil
	}

	timing := &activity.Timing{
		NativeStartedAt: restoreTime(row.NativeStartedAt, 0), NativeEndedAt: restoreTime(row.NativeEndedAt, 0),
		BoundsConflict: row.TimingBoundsConflict, ElapsedConflict: row.TimingElapsedConflict,
	}

	if row.StartedAtSource != nil {
		timing.StartSource = *row.StartedAtSource
	}

	if row.EndedAtSource != nil {
		timing.EndSource = *row.EndedAtSource
	}

	return timing
}
