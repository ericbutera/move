package segment

import (
	"cmp"
	"slices"
	"time"
)

// PeriodBest is a published monthly, weekly or daily winner, never derived by a serving request.
type PeriodBest struct {
	Grain       string
	PeriodStart time.Time
	Best        YearlyBest
}

func PeriodBests(candidates []YearlyBest) []PeriodBest {
	winners := make(map[string]PeriodBest)

	for _, candidate := range candidates {
		if candidate.StartedAt.IsZero() || !validDuration(candidate.DurationSeconds) {
			continue
		}

		instant := candidate.StartedAt.UTC()

		periods := map[string]time.Time{
			"day":   time.Date(instant.Year(), instant.Month(), instant.Day(), 0, 0, 0, 0, time.UTC),
			"month": time.Date(instant.Year(), instant.Month(), 1, 0, 0, 0, 0, time.UTC),
			"week":  progressWeek(instant),
		}
		for grain, start := range periods {
			key := grain + start.Format(time.DateOnly)

			current, found := winners[key]
			if !found || compareYearlyEfforts(candidate, current.Best) < 0 {
				winners[key] = PeriodBest{Grain: grain, PeriodStart: start, Best: candidate}
			}
		}
	}

	result := make([]PeriodBest, 0, len(winners))
	for _, winner := range winners {
		result = append(result, winner)
	}

	slices.SortFunc(result, func(a, b PeriodBest) int {
		if order := cmp.Compare(a.Grain, b.Grain); order != 0 {
			return order
		}

		return a.PeriodStart.Compare(b.PeriodStart)
	})

	first := make(map[string]float64)
	previous := make(map[string]float64)

	for index := range result {
		row := &result[index]
		if _, found := first[row.Grain]; !found {
			first[row.Grain] = row.Best.DurationSeconds
		}

		row.Best.ImprovementPreviousSeconds = nil
		if seconds, found := previous[row.Grain]; found {
			row.Best.ImprovementPreviousSeconds = new(seconds - row.Best.DurationSeconds)
		}

		row.Best.ImprovementFirstSeconds = first[row.Grain] - row.Best.DurationSeconds
		previous[row.Grain] = row.Best.DurationSeconds
	}

	return result
}
