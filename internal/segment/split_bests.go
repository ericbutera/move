package segment

import (
	"cmp"
	"math"
	"slices"
)

// BestSplits publishes one complete population for a supported section count.
func BestSplits(inputs []SplitAttempt, count int) SplitPublication {
	result := SplitPublication{Count: count, Attempts: []SplitAttempt{}, Bests: []SplitBest{}}
	if !ValidSplitCount(count) {
		return result
	}

	for _, input := range inputs {
		if !completeSplitAttempt(input, count) {
			continue
		}

		input.Splits = slices.Clone(input.Splits)
		input.AvailableSeconds = new(0.0)
		result.Attempts = append(result.Attempts, input)
	}

	if len(result.Attempts) == 0 {
		return result
	}

	slices.SortFunc(result.Attempts, func(a, b SplitAttempt) int { return compareSplitEfforts(a.SplitEffort, b.SplitEffort) })
	result.ReferenceID = new(result.Attempts[0].ID)

	result.TheoreticalSeconds = new(0.0)
	for section := range count {
		publishSection(&result, section)
	}

	return result
}

func completeSplitAttempt(attempt SplitAttempt, count int) bool {
	if attempt.Count != count || len(attempt.Splits) != count || !validDuration(attempt.DurationSeconds) {
		return false
	}

	total := 0.0

	for index, split := range attempt.Splits {
		if split.Count != count || split.Section != index+1 || !validDuration(split.Seconds) || !validSplitDistance(split.DistanceMeters) {
			return false
		}

		total += split.Seconds
	}

	return math.Abs(total-attempt.DurationSeconds) <= SplitTimingTolerance
}

func publishSection(result *SplitPublication, section int) {
	candidates := make([]SplitBest, 0, len(result.Attempts))
	for _, attempt := range result.Attempts {
		candidates = append(candidates, SplitBest{Effort: attempt.SplitEffort, Split: attempt.Splits[section]})
	}

	slices.SortFunc(candidates, compareSectionSplits)
	bestSeconds := candidates[0].Split.Seconds

	*result.TheoreticalSeconds += bestSeconds
	for index := range result.Attempts {
		attempt := &result.Attempts[index]
		available := attempt.Splits[section].Seconds - bestSeconds
		attempt.Splits[section].AvailableSeconds = new(available)
		*attempt.AvailableSeconds += available
	}

	for position, best := range candidates[:min(TopSectionEfforts, len(candidates))] {
		best.Position = position
		result.Bests = append(result.Bests, best)
	}
}

func compareSectionSplits(a, b SplitBest) int {
	if order := cmp.Compare(a.Split.Seconds, b.Split.Seconds); order != 0 {
		return order
	}

	return compareSplitChronology(a.Effort, b.Effort)
}

func compareSplitEfforts(a, b SplitEffort) int {
	if order := cmp.Compare(a.DurationSeconds, b.DurationSeconds); order != 0 {
		return order
	}

	return compareSplitChronology(a, b)
}

func compareSplitChronology(a, b SplitEffort) int {
	if a.StartedAt != nil && b.StartedAt != nil {
		if order := a.StartedAt.Compare(*b.StartedAt); order != 0 {
			return order
		}
	}

	if a.StartedAt == nil && b.StartedAt != nil {
		return 1
	}

	if a.StartedAt != nil && b.StartedAt == nil {
		return -1
	}

	return cmp.Compare(a.ID.String(), b.ID.String())
}
