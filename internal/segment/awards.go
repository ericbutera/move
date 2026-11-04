package segment

import "math"

const (
	AwardNone         = ""
	AwardFirst        = "first"
	AwardPersonalBest = "personal-best"
	AwardMatchedBest  = "matched-best"
)

// PersonalBest assigns historical awards to efforts supplied in chronological order.
// Exact-time ties retain the caller's stable effort-ID order, independently of standings.
type PersonalBest struct{ seconds float64 }

func (best *PersonalBest) Award(seconds float64) string {
	if !validDuration(seconds) {
		return AwardNone
	}

	if best.seconds == 0 {
		best.seconds = seconds

		return AwardFirst
	}

	if seconds < best.seconds {
		best.seconds = seconds

		return AwardPersonalBest
	}

	if seconds == best.seconds {
		return AwardMatchedBest
	}

	return AwardNone
}

func validDuration(seconds float64) bool {
	return seconds > 0 && !math.IsNaN(seconds) && !math.IsInf(seconds, 0)
}
