package fit

import (
	"math"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/muktihari/fit/profile/basetype"
	"github.com/muktihari/fit/profile/mesgdef"
)

// FIT summary Timestamp is the message write time, independent of its represented interval.
func summaryEnd(start time.Time, elapsed uint32) *time.Time {
	if start.IsZero() || elapsed == basetype.Uint32Invalid {
		return nil
	}

	return new(start.UTC().Add(time.Duration(elapsed) * time.Millisecond))
}

func resolveTiming(value *activity.Recording, native *mesgdef.Session) {
	summary := &value.Summary
	timing := &activity.Timing{
		NativeStartedAt: recording.TimePointer(native.StartTime),
		NativeTimestamp: recording.TimePointer(native.Timestamp),
	}
	value.Timing = timing

	first, last := recording.SampleTimeBounds(value.Samples)
	if summary.StartedAt != nil {
		timing.StartSource = "fit-session"
	} else if first != nil {
		summary.StartedAt, timing.StartSource = first, "sample-first"
	}

	if summary.EndedAt != nil {
		timing.EndSource = "fit-session-elapsed"
	} else if last != nil {
		summary.EndedAt, timing.EndSource = last, "sample-last"
	}

	timing.BoundsConflict = samplesOutsideBounds(first, last, summary)
	timing.ElapsedConflict = elapsedConflict(summary)
}

func samplesOutsideBounds(first, last *time.Time, summary *activity.Summary) bool {
	if first != nil && summary.StartedAt != nil && first.Before(*summary.StartedAt) {
		return true
	}

	return last != nil && summary.EndedAt != nil && last.After(*summary.EndedAt)
}

func elapsedConflict(summary *activity.Summary) bool {
	if summary.StartedAt == nil || summary.EndedAt == nil || summary.Metrics.Elapsed == nil {
		return false
	}
	// When native start or elapsed is absent, selected sample bounds may disagree with a supplied duration.
	difference := summary.EndedAt.Sub(*summary.StartedAt).Seconds() - *summary.Metrics.Elapsed

	return math.Abs(difference) >= 1
}
