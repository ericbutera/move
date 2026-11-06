package segment

import "github.com/google/uuid"

const OverallLeaderboardLimit = 10

// OverallCandidate is a valid timed effort supplied in duration, exact-time and ID order.
type OverallCandidate struct {
	EffortID, RiderID uuid.UUID
	Seconds           float64
}

type OverallStanding struct {
	OverallCandidate

	Rank int
}

// OverallLeaderboard retains one fastest effort per rider and at most ten riders.
// Equal durations share competition rank; input ordering fixes the tied cutoff.
type OverallLeaderboard struct {
	Results []OverallStanding

	riders map[uuid.UUID]struct{}
	ranks  Standings
}

func (board *OverallLeaderboard) Full() bool {
	return len(board.Results) == OverallLeaderboardLimit
}

func (board *OverallLeaderboard) Add(candidate OverallCandidate) {
	if board.Full() || candidate.EffortID == uuid.Nil || candidate.RiderID == uuid.Nil || !validDuration(candidate.Seconds) {
		return
	}

	if _, exists := board.riders[candidate.RiderID]; exists {
		return
	}

	if board.riders == nil {
		board.riders = make(map[uuid.UUID]struct{}, OverallLeaderboardLimit)
	}

	board.riders[candidate.RiderID] = struct{}{}
	rank := board.ranks.Add(&candidate.Seconds)
	board.Results = append(board.Results, OverallStanding{OverallCandidate: candidate, Rank: rank})
}
