package segment

import (
	"cmp"
	"slices"
	"time"

	"github.com/google/uuid"
)

// YearlyBest uses the effort's UTC year and exact start for deterministic ties.
type YearlyBest struct {
	Percentile                 *float64  `json:"-"`
	Year                       int       `json:"year"`
	EffortID                   uuid.UUID `json:"effort_id"`
	ActivityID                 uuid.UUID `json:"activity_id"`
	RecordingID                uuid.UUID `json:"-"`
	Title                      string    `json:"title"`
	StartedAt                  time.Time `json:"started_at"`
	DurationSeconds            float64   `json:"duration_seconds"`
	ImprovementPreviousSeconds *float64  `json:"improvement_previous_seconds"`
	ImprovementFirstSeconds    float64   `json:"improvement_first_seconds"`
}

type YearlyBests struct{ years map[int]YearlyBest }

func (bests *YearlyBests) Add(candidate YearlyBest) {
	if candidate.StartedAt.IsZero() || !validDuration(candidate.DurationSeconds) {
		return
	}

	candidate.Year = candidate.StartedAt.UTC().Year()

	if bests.years == nil {
		bests.years = make(map[int]YearlyBest)
	}

	current, found := bests.years[candidate.Year]
	if !found || compareYearlyEfforts(candidate, current) < 0 {
		bests.years[candidate.Year] = candidate
	}
}

func (bests *YearlyBests) Results() []YearlyBest {
	years := make([]YearlyBest, 0, len(bests.years))
	for _, best := range bests.years {
		years = append(years, best)
	}

	slices.SortFunc(years, func(a, b YearlyBest) int { return cmp.Compare(a.Year, b.Year) })

	for index := range years {
		years[index].ImprovementPreviousSeconds = nil

		years[index].ImprovementFirstSeconds = years[0].DurationSeconds - years[index].DurationSeconds
		if index > 0 {
			years[index].ImprovementPreviousSeconds = new(years[index-1].DurationSeconds - years[index].DurationSeconds)
		}
	}

	return years
}

func compareYearlyEfforts(a, b YearlyBest) int {
	if order := cmp.Compare(a.DurationSeconds, b.DurationSeconds); order != 0 {
		return order
	}

	if order := a.StartedAt.Compare(b.StartedAt); order != 0 {
		return order
	}

	return cmp.Compare(a.EffortID.String(), b.EffortID.String())
}
