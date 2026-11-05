package fit

import (
	"sort"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
)

type ownedRange struct {
	first, count int
	conflict     bool
}

// Session starts fence ownership. At an overlap/shared boundary the later session owns the row.
// Gaps and trailing/untimed rows remain retained; native end declarations are never stretched.
func sessionRanges(sessions []activity.Session, count int, instant func(int) *time.Time) ([]ownedRange, error) {
	ranges := make([]ownedRange, len(sessions))

	previous := 0
	for i := range count {
		owner := previous

		timestamp := instant(i)
		if timestamp != nil {
			owner = max(0, sort.Search(len(sessions), func(j int) bool { return sessions[j].StartedAt.After(*timestamp) })-1)
			if owner < previous {
				return nil, recording.Invalid("FIT rows reverse across session boundaries")
			}
		}

		ranges[owner].count++
		ranges[owner].conflict = ranges[owner].conflict || outsideSession(timestamp, sessions[owner])
		previous = owner
	}

	first := 0
	for i := range ranges {
		ranges[i].first = first
		first += ranges[i].count
	}

	return ranges, nil
}

func validateSessionStarts(sessions []activity.Session) error {
	for i, session := range sessions {
		if session.StartedAt == nil || session.EndedAt == nil {
			return recording.Invalid("multisession FIT requires declared start and elapsed intervals")
		}

		if i > 0 && !session.StartedAt.After(*sessions[i-1].StartedAt) {
			return recording.Invalid("FIT session starts must increase in source order")
		}
	}

	return nil
}

func outsideSession(instant *time.Time, session activity.Session) bool {
	return instant != nil && (instant.Before(*session.StartedAt) || instant.After(*session.EndedAt))
}
