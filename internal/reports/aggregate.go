package reports

import (
	"slices"
	"time"

	"github.com/ericbutera/move/internal/activity"
)

type Grouping struct {
	Report    string
	Interval  string
	TimeBasis string
	Location  *time.Location
	Start     time.Time
	End       time.Time
}

func (group Grouping) Period(date time.Time) time.Time {
	local := date.In(group.Location)
	year, month, day := local.Date()

	switch group.Interval {
	case "year":
		month, day = time.January, 1
	case "month":
		day = 1
	default:
	}

	return time.Date(year, month, day, 0, 0, 0, 0, group.Location)
}

func (group Grouping) Next(date time.Time) time.Time {
	switch group.Interval {
	case "year":
		return date.AddDate(1, 0, 0)
	case "month":
		return date.AddDate(0, 1, 0)
	default:
		return date.AddDate(0, 0, 1)
	}
}

type accumulation struct {
	result  Result
	years   map[int]Totals
	periods map[string]map[activity.Sport]Totals
	first   time.Time
	last    time.Time
}

func Aggregate(entries []Entry, group Grouping) (Result, error) {
	state := accumulation{
		result: Result{Years: []Year{}, Points: []ReportPoint{}, Sports: []activity.Sport{}},
		years:  make(map[int]Totals), periods: make(map[string]map[activity.Sport]Totals),
	}
	for _, entry := range entries {
		state.add(entry, group)
	}

	for year, totals := range state.years {
		state.result.Years = append(state.result.Years, Year{Year: year, Totals: totals.Finish()})
	}

	slices.SortFunc(state.result.Years, func(left, right Year) int { return left.Year - right.Year })
	slices.Sort(state.result.Sports)

	state.result.Totals = state.result.Totals.Finish()
	if err := state.chart(group); err != nil {
		return Result{}, err
	}

	return state.result, nil
}

func (state *accumulation) add(entry Entry, group Grouping) {
	if entry.StartedAt == nil {
		state.result.Undated++

		return
	}

	date := group.Period(*entry.StartedAt)
	if state.first.IsZero() || date.Before(state.first) {
		state.first = date
	}

	if state.last.IsZero() || date.After(state.last) {
		state.last = date
	}

	add(&state.result.Totals, entry, group.TimeBasis)
	year := entry.StartedAt.In(group.Location).Year()
	totals := state.years[year]
	add(&totals, entry, group.TimeBasis)
	state.years[year] = totals

	key := date.Format(time.DateOnly)
	if state.periods[key] == nil {
		state.periods[key] = make(map[activity.Sport]Totals)
	}

	totals = state.periods[key][entry.Sport]
	add(&totals, entry, group.TimeBasis)

	state.periods[key][entry.Sport] = totals
	if !slices.Contains(state.result.Sports, entry.Sport) {
		state.result.Sports = append(state.result.Sports, entry.Sport)
	}
}

func (state *accumulation) chart(group Grouping) error {
	first, last := state.first, state.last
	if !group.Start.IsZero() {
		first = group.Period(group.Start)
	}

	if !group.End.IsZero() {
		last = group.Period(group.End.AddDate(0, 0, -1))
	}

	if first.IsZero() || last.IsZero() {
		return nil
	}

	for date := first; !date.After(last); date = group.Next(date) {
		if len(state.result.Points) >= 366 {
			return ErrBuckets
		}

		key := date.Format(time.DateOnly)

		point := ReportPoint{Period: key, Values: make(map[string]*float64), Known: make(map[string]int), Activities: make(map[string]int)}
		for _, sport := range state.result.Sports {
			totals := state.periods[key][sport].Finish()

			value := totals.Metric(group.Report).Value
			if totals.Activities == 0 && group.Report != "average-heart-rate" && group.Report != "max-heart-rate" {
				value = new(float64)
			}

			point.Values[string(sport)] = value
			point.Known[string(sport)] = totals.Metric(group.Report).Known
			point.Activities[string(sport)] = totals.Activities
		}

		state.result.Points = append(state.result.Points, point)
	}

	return nil
}
