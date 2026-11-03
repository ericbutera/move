package fit

import (
	"math"
	"time"

	"github.com/ericbutera/move/internal/activity"
)

// resolveTiming repairs only demonstrably impossible equal native bounds.
// Other supplied bounds remain authoritative, with conflicts retained for review.
func resolveTiming(value *activity.Recording) {
	summary := &value.Summary

	timing := &activity.Timing{NativeStartedAt: summary.StartedAt, NativeEndedAt: summary.EndedAt}

	value.Timing = timing

	equalNativeBounds := equalBounds(summary)

	first, last := sampleTimeBounds(value.Samples)

	if summary.StartedAt != nil {
		timing.StartSource = "fit-session"
	} else if first != nil {
		summary.StartedAt, timing.StartSource = first, "sample-first"
	}

	if summary.EndedAt != nil {
		timing.EndSource = "fit-session"
	} else if last != nil {
		summary.EndedAt, timing.EndSource = last, "sample-last"
	}

	timing.BoundsConflict = samplesOutsideBounds(first, last, summary)

	timing.ElapsedConflict = elapsedConflict(summary)

	if equalNativeBounds {
		repairEqualEnd(summary, timing, first, last)

		timing.ElapsedConflict = timing.ElapsedConflict || elapsedConflict(summary)
	}
}

func sampleTimeBounds(samples []activity.Sample) (first, last *time.Time) {
	for _, sample := range samples {
		if sample.Time == nil {
			continue
		}

		if first == nil || sample.Time.Before(*first) {
			first = sample.Time
		}

		if last == nil || sample.Time.After(*last) {
			last = sample.Time
		}
	}

	return first, last
}

func samplesOutsideBounds(first, last *time.Time, summary *activity.Summary) bool {
	if first != nil && summary.StartedAt != nil && first.Before(*summary.StartedAt) {
		return true
	}

	return last != nil && summary.EndedAt != nil && last.After(*summary.EndedAt)
}

func equalBounds(summary *activity.Summary) bool {
	return summary.StartedAt != nil && summary.EndedAt != nil && summary.StartedAt.Equal(*summary.EndedAt)
}

func elapsedConflict(summary *activity.Summary) bool {
	if summary.StartedAt == nil || summary.EndedAt == nil || summary.Metrics.Elapsed == nil {
		return false
	}
	// Native FIT timestamps have one-second precision; elapsed has millisecond precision.

	difference := summary.EndedAt.Sub(*summary.StartedAt).Seconds() - *summary.Metrics.Elapsed

	return math.Abs(difference) >= 1
}

func repairEqualEnd(summary *activity.Summary, timing *activity.Timing, first, last *time.Time) {
	if elapsed := summary.Metrics.Elapsed; elapsed != nil && *elapsed > 0 {
		// FIT elapsed is a bounded uint32 millisecond count, so this conversion cannot overflow.
		end := summary.StartedAt.Add(time.Duration(math.Round(*elapsed*1000)) * time.Millisecond)

		candidate := *summary

		candidate.EndedAt = &end

		if !samplesOutsideBounds(first, last, &candidate) {
			summary.EndedAt, timing.EndSource = &end, "fit-session-elapsed-v1"

			return
		}
	}

	if last != nil && last.After(*summary.StartedAt) {
		summary.EndedAt, timing.EndSource = last, "sample-last-invalid-fit-end-v1"
	}
}
